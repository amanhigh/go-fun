package manager

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/amanhigh/go-fun/common/util"
	"github.com/amanhigh/go-fun/models/common"
	"github.com/amanhigh/go-fun/models/tax"
)

type GainsComputationManager interface {
	ComputeGainsFromTrades(ctx context.Context, trades []tax.Trade) ([]tax.Gains, common.HttpError)
}

// GainsComputationManagerImpl handles FIFO-based gains computation from trades
type GainsComputationManagerImpl struct {
	splitManager SplitManager
}

// NewGainsComputationManager creates a new GainsComputationManager
func NewGainsComputationManager(splitManager SplitManager) *GainsComputationManagerImpl {
	return &GainsComputationManagerImpl{
		splitManager: splitManager,
	}
}

var _ GainsComputationManager = (*GainsComputationManagerImpl)(nil)

// PositionLot represents a buy position lot for FIFO matching
type PositionLot struct {
	BuyDate    time.Time
	Quantity   float64
	USDPrice   float64
	Commission float64
	Symbol     string
}

func (g *GainsComputationManagerImpl) ComputeGainsFromTrades(ctx context.Context, trades []tax.Trade) ([]tax.Gains, common.HttpError) {
	// The caller provides trades sorted chronologically.
	// NormalizeTrades preserves input order, so the normalized slice
	// remains sorted and is safe for FIFO processing.
	normalizedTrades, httpErr := g.splitManager.NormalizeTrades(ctx, trades)
	if httpErr != nil {
		return nil, httpErr
	}

	// Track buy positions by symbol using FIFO
	// FIXME: #A Symbol alone cannot identify transferred lots when both accounts
	// hold the same ETF. Link source and destination by security ID and transfer
	// evidence. Test moving only some lots, retaining their original dates and
	// remaining costs, then selling at each broker without consuming a lot twice.
	buyPositions := make(map[string][]PositionLot)
	var gains []tax.Gains

	for _, trade := range normalizedTrades {
		tradeDate, err := time.Parse(time.DateOnly, trade.Date)
		if err != nil {
			return nil, common.NewHttpError(fmt.Sprintf("invalid trade date '%s': %v", trade.Date, err), http.StatusBadRequest)
		}

		// Normalize trade type to uppercase for consistent matching
		normalizedType := strings.ToUpper(trade.Type)

		switch normalizedType {
		case tax.TRADE_TYPE_BUY:
			// Add to buy positions for this symbol
			lot := PositionLot{
				BuyDate:    tradeDate,
				Quantity:   trade.Quantity,
				USDPrice:   trade.USDPrice,
				Commission: trade.Commission,
				Symbol:     trade.Symbol,
			}
			buyPositions[trade.Symbol] = append(buyPositions[trade.Symbol], lot)

		case tax.TRADE_TYPE_SELL:
			// Match against existing buy positions using FIFO
			sellGains, httpErr := g.matchSellWithBuys(trade, tradeDate, buyPositions)
			if httpErr != nil {
				return nil, httpErr
			}
			gains = append(gains, sellGains...)
		}
	}

	return gains, nil
}

// matchSellWithBuys matches a sell transaction with buy positions using FIFO
func (g *GainsComputationManagerImpl) matchSellWithBuys(sellTrade tax.Trade, sellDate time.Time, buyPositions map[string][]PositionLot) ([]tax.Gains, common.HttpError) {
	lots, exists := buyPositions[sellTrade.Symbol]
	if !exists || len(lots) == 0 {
		return nil, common.NewHttpError(fmt.Sprintf("no buy positions found for sell trade: %s", sellTrade.Symbol), http.StatusBadRequest)
	}

	gains, updatedLots, remainingQuantity := g.processFIFOMatching(sellTrade, sellDate, lots)

	// Update buy positions
	buyPositions[sellTrade.Symbol] = updatedLots

	// BUG: [MEDIUM] Floating-point subtraction can leave a positive residue and reject a fully matched fractional-share sale.
	// Check if we have unmatched sell quantity
	if remainingQuantity > 0 {
		return nil, common.NewHttpError(fmt.Sprintf("insufficient buy quantity for sell trade: %s, remaining: %.2f", sellTrade.Symbol, remainingQuantity), http.StatusBadRequest)
	}

	return gains, nil
}

// processFIFOMatching processes sell trade against buy lots using FIFO order
func (g *GainsComputationManagerImpl) processFIFOMatching(sellTrade tax.Trade, sellDate time.Time, lots []PositionLot) ([]tax.Gains, []PositionLot, float64) {
	var gains []tax.Gains
	var updatedLots []PositionLot
	remainingQuantity := sellTrade.Quantity

	for _, lot := range lots {
		if remainingQuantity <= 0 {
			updatedLots = append(updatedLots, lot)
			continue
		}

		quantityToMatch := g.calculateQuantityToMatch(remainingQuantity, lot.Quantity)
		gain := g.createGainFromLot(sellTrade, sellDate, lot, quantityToMatch)
		gains = append(gains, gain)

		// Update remaining quantities
		// BUG: [HIGH] Partial sales reduce lot quantity without reducing its remaining commission, causing duplicate commission deductions on subsequent sales.
		// Regression: a 100-unit buy with a $10 fee sold in two halves currently
		// allocates $5 then $10. Carry forward the unallocated fee so the sum equals
		// the single-sale result, including when custody changes between sales.
		remainingQuantity -= quantityToMatch
		lot.Quantity -= quantityToMatch

		// Keep lot if it has remaining quantity
		if lot.Quantity > 0 {
			updatedLots = append(updatedLots, lot)
		}
	}

	return gains, updatedLots, remainingQuantity
}

// calculateQuantityToMatch determines how much quantity to match from a lot
func (g *GainsComputationManagerImpl) calculateQuantityToMatch(remainingQuantity, lotQuantity float64) float64 {
	if remainingQuantity > lotQuantity {
		return lotQuantity
	}
	return remainingQuantity
}

// createGainFromLot creates a gain record from matching a sell trade with a buy lot
func (g *GainsComputationManagerImpl) createGainFromLot(sellTrade tax.Trade, sellDate time.Time, lot PositionLot, quantityToMatch float64) tax.Gains {
	// Calculate PNL for this matched portion
	// FIXME: #B Rounded unit prices can disagree with execution totals. Reconcile
	// each broker's gross or net cash convention with confirmations before allocating
	// costs. Check that a commission included in cash is never deducted twice.
	pnl := (sellTrade.USDPrice - lot.USDPrice) * quantityToMatch

	// Commission allocation - proportional to quantity
	buyCommissionPortion := lot.Commission * (quantityToMatch / lot.Quantity)
	sellCommissionPortion := sellTrade.Commission * (quantityToMatch / sellTrade.Quantity)
	totalCommission := buyCommissionPortion + sellCommissionPortion

	// Adjust PNL for commissions
	pnl -= totalCommission

	// Round PNL and Commission to 2 decimal places to avoid floating point precision issues
	pnl = util.RoundToDecimals(pnl, 2)
	totalCommission = util.RoundToDecimals(totalCommission, 2)

	// FIXME: #A Validate the applicable instrument and acquisition-date rules
	// before using a generic holding period for foreign bond ETFs. Test lots on
	// both sides of a rule change and preserve the original date across ACATS.
	// Classify as STCG or LTCG (2-year rule for foreign stocks)
	gainType := g.classifyGainType(lot.BuyDate, sellDate)

	return tax.Gains{
		Symbol:     sellTrade.Symbol,
		BuyDate:    lot.BuyDate.Format(time.DateOnly),
		SellDate:   sellDate.Format(time.DateOnly),
		Quantity:   quantityToMatch,
		PNL:        pnl,
		Commission: totalCommission,
		Type:       gainType,
		Broker:     sellTrade.Broker,
	}
}

// classifyGainType determines if gain is STCG or LTCG based on holding period
// For foreign stocks: LTCG >= 24 months, STCG < 24 months
func (g *GainsComputationManagerImpl) classifyGainType(buyDate, sellDate time.Time) string {
	holdingPeriod := sellDate.Sub(buyDate)

	// BUG: [HIGH] A fixed 730-day threshold can classify holdings spanning a leap day as LTCG before 24 calendar months have elapsed.
	// Test the day before, on and after the calendar anniversary, including
	// leap years. Use the applicable inclusive or exclusive legal boundary.
	// Foreign stocks: 2 years = 730 days (accounting for potential leap years)
	const (
		foreignStockLTCGDays = 730
		hoursPerDay          = 24
	)
	twoYears := foreignStockLTCGDays * hoursPerDay * time.Hour

	if holdingPeriod >= twoYears {
		return tax.GAIN_TYPE_LTCG
	}
	return tax.GAIN_TYPE_STCG
}
