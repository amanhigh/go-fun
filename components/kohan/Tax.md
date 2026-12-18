# Reporting U.S. Foreign Assets & Income for Indian Income Tax Returns

## Introduction

This document outlines the system and methodologies used for computing and reporting United States (U.S.) based foreign assets and income, pertinent to Indian Income Tax Returns (ITR). Indian residents holding foreign assets are required to declare them in **Schedule FA (Foreign Assets)**. Additionally, income derived from these foreign assets, such as dividends, interest, and capital gains, must be reported, often involving **Schedule FSI (Foreign Source Income)**.

This system is designed to assist in these declarations by specifically focusing on U.S. foreign assets. It automates the collation of financial data and performs necessary calculations to generate a tax summary. This summary includes key figures for:

*   **Dividends:** Income received from U.S. equities.
*   **Interest:** Income earned from U.S. sources.
*   **Capital Gains/Losses:** Profits or losses realized from the sale of U.S. assets.
*   **Asset Positions:** Valuation of U.S. asset holdings, crucial for Schedule FA (e.g., peak and year-end balances).

**Note:** Fractional shares/positions are not supported or recommended in this workflow.
Fractional holdings generally cannot be transferred across brokers (unlike whole shares, they
typically must be liquidated before migrating), so holdings should be whole shares to remain portable if the broker changes.

The subsequent sections will detail how each component of this tax summary is computed, referencing the data sources and methodologies employed.

**Disclaimer:**
*This system and its documentation are for informational purposes only and should not be considered as financial or legal advice. Users are strongly advised to consult with a qualified Chartered Accountant (CA) for validation of the data and for professional advice regarding their specific tax filing requirements and financial matters.*

## Tax Summary Components & Computations

This section details how each component of the tax summary is derived. The system aims to provide these figures in Indian Rupees (INR) after appropriate currency conversions.

### 1. Capital Gains/Losses (INRGains)

This component details the computation of capital gains or losses arising from the sale of U.S. equity shares. These are reported in the ITR, typically under schedules for capital gains and Foreign Source Income (FSI).

*   **Data Sources:**
    *   **Brokerage Transaction Data:** Details of buy and sell transactions.
        *Example Data:* `Symbol: AAPL, BuyDate: 2023-01-15, SellDate: 2024-01-17, Quantity: 10, PNL_USD: 100.00, Type: STCG`
    *   **Historical Exchange Rates (SBI TT Buy Rates):** Daily rates for USD to INR conversion.
        *Example Data:* `DATE: 2023-12-31, TT BUY: 83.15`

*   **Identification of Gain/Loss Type:**
    *   **Holding Period:** The duration for which shares are held is calculated from the buy date to the sell date.
    *   **Short-Term Capital Gain (STCG):** If U.S. shares are held for 24 months or less.
    *   **Long-Term Capital Gain (LTCG):** If U.S. shares are held for more than 24 months.
    *   The system classifies gains based on this holding period.

*   **Profit/Loss (P&L) Calculation in USD:**
    *   For each sale, the P&L is determined in USD. This is typically the net profit or loss from that specific transaction lot, after considering buy price, sell price, quantity, and any commissions.
        *Example: Selling 10 shares of AAPL resulting in a P&L of $100 USD.*

*   **Currency Conversion to INR:**
    *   **Exchange Rate Rule:** For converting capital gains/losses to INR, the State Bank of India (SBI) Telegraphic Transfer (TT) Buying rate prevailing on the *last day of the month immediately preceding the month in which the shares were sold* is generally applied.
    *   The system identifies the appropriate exchange rate (`TTRate`) and the effective date of that rate (`TTDate`) based on this rule.
    *   The P&L in USD is then multiplied by this `TTRate` to arrive at the INR equivalent. The `INRGains` data structure holds this INR value.

*   **Tax Implications in India:**
    *   It's important to note that the U.S. generally does not deduct tax at source on capital gains for non-resident aliens (which includes most Indian residents investing in U.S. stocks).
    *   Therefore, the full tax liability on these foreign capital gains (both STCG and LTCG, taxed at applicable rates) is typically payable in India at the time of filing the Income Tax Return.
    *   These gains are reported in the Capital Gains schedule and Schedule FSI of the ITR.

### 2. Dividends (INRDividends)

This section outlines the computation of dividend income received from U.S. equity shares. Dividend income from foreign sources is taxable in India and must be reported in Schedule FSI.

*   **Data Sources:**
    *   **Dividend Statements/Records:** Information provided by the broker regarding dividends credited.
        *Example Data:* `Symbol: MSFT, Date: 2024-02-20, Amount_USD: 50.00, Tax_USD: 12.50, Net_USD: 37.50`
    *   **Historical Exchange Rates (SBI TT Buy Rates):** Daily rates for USD to INR conversion.
        *Example Data:* `DATE: 2024-02-20, TT BUY: 83.05`

*   **Dividend Components:**
    *   **Gross Dividend:** The total dividend amount declared by the U.S. company before any tax withholding.
    *   **Tax Deducted at Source (TDS) in the U.S.:** The U.S. typically withholds tax on dividends paid to non-residents. For Indian residents, this is often at a rate of 25% (unless a lower rate is applicable under the India-U.S. Double Taxation Avoidance Agreement (DTAA), e.g., if specific forms like W-8BEN have been submitted and accepted).
    *   **Net Dividend:** The amount received after U.S. TDS. (Gross Dividend - U.S. TDS).

*   **Currency Conversion to INR:**
    *   **Exchange Rate Rule:** For converting dividend income, the SBI Telegraphic Transfer (TT) Buying rate on the *last day of the month immediately preceding the month in which the dividend is declared, distributed, or paid by the foreign company* is generally used.
    *   The system applies the appropriate `TTRate` (exchange rate) for the `TTDate` (effective date of rate) to both the Gross Dividend amount and the U.S. TDS amount separately to arrive at their INR equivalents.
    *   The `INRDividend` data structure stores these values. The `INRValue()` method typically represents the Gross Dividend in INR.

*   **Tax Implications in India:**
    *   The Gross Dividend (converted to INR) is taxable in India as "Income from Other Sources" or under the relevant income head.
    *   **Foreign Tax Credit (FTC):** The tax deducted in the U.S. (U.S. TDS, converted to INR) can usually be claimed as a Foreign Tax Credit in India against the Indian tax liability on that dividend income, subject to DTAA provisions and filing Form 67. This helps prevent double taxation.
    *   This income is reported in Schedule FSI, and FTC is claimed in Schedule TR and Form 67.

### 3. Interest (INRInterest)

This section covers the computation of interest income earned from U.S. sources, primarily focusing on interest accrued on cash balances held in U.S. brokerage accounts. This income is taxable in India and reported in Schedule FSI.

*   **Data Sources:**
    *   **Interest Statements/Records:** Information from the U.S. brokerage detailing interest credited on cash balances.
        *Example Data:* `Symbol: CASH_USD, Date: 2024-03-31, Amount_USD: 20.00`
    *   **Historical Exchange Rates (SBI TT Buy Rates):** Daily rates for USD to INR conversion.
        *Example Data:* `DATE: 2024-03-31, TT BUY: 83.20`

*   **Interest Components:**
    *   **Gross Interest:** The total interest amount credited.
    *   **Tax Deducted at Source (TDS) in the U.S.:** While the U.S. *can* withhold tax on certain types of interest, for interest earned by Indian residents on cash balances in U.S. brokerage accounts, tax is typically *not* withheld by the U.S., provided appropriate documentation (like Form W-8BEN) is on file with the broker. The system is capable of processing U.S. TDS on interest if such data is provided in the input records.
    *   **Net Interest:** The amount received after any U.S. TDS (if applicable and reported in input).

*   **Currency Conversion to INR:**
    *   **Exchange Rate Rule:** For converting interest income, the SBI Telegraphic Transfer (TT) Buying rate on the *last day of the month immediately preceding the month in which the interest is credited or paid* is generally used.
    *   The system applies the `TTRate` to the Gross Interest amount (and U.S. TDS, if any) to convert them to INR.
    *   The `INRInterest` data structure holds this INR value. The `INRValue()` method represents the Gross Interest in INR.

*   **Tax Implications in India:**
    *   The Gross Interest (converted to INR) is taxable in India under "Income from Other Sources."
    *   If U.S. tax was indeed withheld on interest (and reported in the input data), a Foreign Tax Credit (FTC) can generally be claimed in India against the Indian tax liability on that interest income, subject to DTAA provisions and filing Form 67. However, as typically no U.S. tax is withheld on interest from U.S. brokerage cash balances for Indian residents, FTC for this specific income source is often not applicable.
    *   This income is reported in Schedule FSI.

### 4. Asset Valuations (INRValuations) and Associated Income

This component is crucial for reporting in **Schedule FA (Foreign Assets)** of the Indian Income Tax Return. It involves determining the value of U.S. equity holdings at specific points in time, converting these values to INR, and also reporting the total gross income generated by that specific asset during the period. **For U.S. assets, Schedule FA reporting typically aligns with the U.S. calendar year (January 1st to December 31st) as the accounting period.**

*   **Data Sources:**
    *   **Brokerage Transaction Data:** Details of buy and sell transactions for U.S. equities within the relevant calendar year.
        *Example Data:* `Symbol: AAPL, Date: 2023-11-10, Type: BUY, Quantity: 10, Price_USD: 175.00`
    *   **Historical Acquisition Data:** Records of the first purchase for any share held, potentially from prior years, to establish the "Initial Value."
    *   **Dividend Statements/Records:** For calculating income from the asset.
        *Example Data:* `Symbol: AAPL, Date: 2023-05-15, Amount_USD: 50.00`
    *   **Daily Stock Price Data:** Historical end-of-day prices for U.S. tickers.
        *Example Data (Conceptual):* `Ticker: AAPL, Date: 2023-12-31, Close_Price_USD: 180.00`
    *   **Historical Exchange Rates (SBI TT Buy Rates):** Daily rates for USD to INR conversion.
        *Example Data:* `DATE: 2023-12-31, TT BUY: 83.20`

*   **Key Valuation and Income Points for Schedule FA (All values in INR, for the U.S. Calendar Year Jan 1st - Dec 31st):**
    Schedule FA requires reporting the following for each foreign asset:
    1.  **Initial Value (Cost of Acquisition):**
        *   Represented by the `FirstPosition` in the `INRValuation` data structure. For detailed calculation rules, scenarios (carry-over, fresh acquisition, liquidation & re-acquisition), and examples, refer to the **"Initial Value (FirstPosition) Calculation Details"** section.
    2.  **Peak Balance Value during the accounting period (January 1st - December 31st):**
        *   The **highest INR value** of the total holding, calculated as `(Total_Quantity_Held_on_Day_X * USD_Market_Price_on_Day_X) * SBI_TT_Buy_Exchange_Rate_on_Day_X` for every day shares were held.
        *   The `PeakPosition` in the `INRValuation` data structure captures this.
    3.  **Closing Balance Value as at the end of the accounting period (December 31st):**
        *   Market value (USD) of the total holding as of December 31st, converted to INR using the SBI TT Buy rate on that date (or closest preceding).
        *   The `YearEndPosition` in the `INRValuation` data structure captures this.
    4.  **Total gross amount paid/credited with respect to the holding during the period:**
        *   This represents the total income generated by this specific asset during the calendar year. For U.S. equity shares, this primarily includes **gross dividends** received.
        *   The system will sum the gross dividend amounts (in USD) received from this specific stock during the calendar year.
        *   This total gross dividend (USD) is then converted to INR. **Exchange Rate Rule:** Each dividend contributing to this sum will be converted using its respective applicable rate (SBI TT Buying rate on the last day of the month immediately preceding the month in which the dividend was declared/paid), and then these INR amounts will be summed.
        *   *Note: While individual dividend incomes are detailed in Section 2 (INRDividends) for Schedule FSI, the sum of these gross dividends (in INR) for a specific asset is also computed by the system for reporting in Schedule FA against that asset.* *(Implementation for this specific aggregation is planned).*

*   **Currency Conversion for Valuations:**
    *   **Specific Date Rule (for Valuation Points 1, 2, 3):** SBI TT Buying rate on the *specific date of valuation* (Initial Acquisition, Peak, Closing) is applied.
    *   **Preceding Month-End Rule (for Income - Point 4):** For the "Total gross amount paid/credited" (which is income like dividends), the exchange rate rule applicable to that income type (e.g., last day of the preceding month for dividends) is used for conversion before summing.
    *   **Closest Date Application:** If an exact date's rate is unavailable, the closest preceding available rate is used.

*   **Relevance for ITR:**
    *   The INR values for "Initial Value," "Peak Balance Value," "Closing Balance Value," and "Total gross amount paid/credited" for each U.S. asset are reported in Schedule FA.
    *   Other details like country name, entity name, etc., are also required.

### 5. Security Info (Generated Workbook Tab)

The final Excel report (`tax_summary_YYYY.xlsx`) includes a **"Security Info"** worksheet that lists each foreign security held during the reporting year, providing the metadata fields required for Schedule FA compliance. This tab is generated automatically during the report-generation phase.

*   **Source Data:** The sheet is derived from the **unique valuation tickers** (`INRValuation.Ticker`). For each distinct ticker, the system resolves security metadata via `TickerManager.GetSecurityInfo`, which queries Yahoo Finance for the entity's official name, exchange, and security type (e.g., `EQUITY`).

*   **Columns:**

    | Column | Description |
    |--------|-------------|
    | Sr No | 1-indexed row number |
    | Symbol | Ticker symbol (e.g., `AAPL`) |
    | Country Name | `USA` — hardcoded Vested-compatible constant |
    | Name of entity | Resolved entity name with symbol suffix, e.g., `Apple Inc. (AAPL)` |
    | Address | `USA` — hardcoded Vested-compatible constant |
    | Zip code | `99999999` — hardcoded Vested-compatible constant |
    | Nature of entity | Security type from Yahoo metadata (e.g., `EQUITY`) |

*   **Sorting:** Rows are deterministic — sorted by **Symbol ascending**.

*   **Vested Compatibility:** `Country Name`, `Address`, and `Zip code` use fixed constants (`USA`, `USA`, `99999999`) that match the Vested brokerage report format expected by the ITR filing workflow.

## Data Organization & Directory Structure

The tax system organizes data into three immutable layers (Input, Data, Output) within **FARoot** (`~/Downloads/FACompute/`) at runtime. This structure ensures data integrity, reproducibility, and clear separation of concerns.

### Layer Architecture

The system uses a **three-layer immutable data architecture**:

1. **Layer 1 (Input):** User-provided brokerage exports and parsed transaction data
2. **Layer 2 (Data):** External reference data (ticker prices, exchange rates)
3. **Layer 3 (Output):** System-generated results and computations

### Directory Structure (Runtime: FARoot = ~/Downloads/FACompute/)

```
FARoot (~/Downloads/FACompute/)
├── Input/                                    [LAYER 1: User Input]
│   ├── Brokerage/
│   │   └── vested.xlsx                      DriveWealth brokerage export
│   │
│   └── Parsed/
│       ├── trades.csv                       From `tax vested parse`
│       ├── dividends.csv                    From `tax vested parse`
│       └── interest.csv                     From `tax vested parse`
│
├── Data/                                    [LAYER 2: External Data]
│   ├── Tickers/
│   │   ├── AAPL.json                        Historical daily prices from Yahoo Finance
│   │   ├── MSFT.json
│   │   ├── VWO.json
│   │   ├── IEF.json
│   │   └── NVDA.json                        (auto-downloaded on first use)
│   │
│   └── Reference/
│       └── sbi_rates.csv                    SBI TT Buy rates (USD-INR)
│
└── Output/                                  [LAYER 3: Generated]
    ├── Computed/
    │   └── gains.csv                        From FIFO algorithm
    │
    ├── YearEndBalance/
    │   ├── accounts_2023.csv                Computed year-end portfolio (2023)
    │   ├── accounts_2024.csv                Computed year-end portfolio (2024)
    │   └── accounts_2025.csv                Computed year-end portfolio (2025)
    │
    └── Reports/
        └── tax_summary_2024.xlsx            Final ITR report with INR conversions
```

### Test Data Structure (components/kohan/testdata/tax/)

Test data follows the same three-layer immutable structure as runtime: `Input/`, `Data/`, and `Output/` subdirectories with same organization.

### Layer Definitions & Detailed Specifications

| Layer | Name | Location | Content | Mutable? | Source | Purpose |
|-------|------|----------|---------|----------|--------|---------|
| **1** | **Input** | `Input/vested.xlsx` | Brokerage export | ❌ No | User download | Tax period data |
| **2** | **Data** | `Data/Tickers/` + `Data/Reference/` | Prices, FX rates | ❌ No | Yahoo, SBI | Historical facts |
| **3** | **Output** | `Output/*` | All results | ✅ Yes | System | Computation results |

### Layer 1: Input (Immutable - User Provided)

**Location:** `~/Downloads/FACompute/Input/`

**Input/Brokerage/**
- **`vested.xlsx`** - DriveWealth brokerage export
  - Contains all transaction records: trades, dividends, interest, fees
  - User downloads directly from broker
  - System never modifies this file
  - Source of truth for tax period data

**Input/Parsed/**
- **`trades.csv`** - Buy/sell transactions extracted from vested.xlsx
- **`dividends.csv`** - Dividend records extracted from vested.xlsx
- **`interest.csv`** - Interest records extracted from vested.xlsx
- Generated by `tax vested parse` command and stored here for subsequent computations

### Layer 2: Data (Immutable - Once Downloaded)

**Location:** `~/Downloads/FACompute/Data/`

- **`Data/Tickers/*.json`** - Historical daily stock prices
  - Downloaded from Yahoo Finance on first request
  - Cached locally to avoid repeated API calls
  - Historical prices never change (price on 2023-12-31 is always the same)
  - Tickers include: AAPL, MSFT, VWO, IEF, NVDA

- **`Data/Reference/sbi_rates.csv`** - USD-INR exchange rates
  - SBI Telegraphic Transfer (TT) Buy rates
  - Downloaded/updated periodically from SBI
  - Used for currency conversions
  - Historical rates never change

### Layer 3: Output (Mutable - Generated at Runtime)

**Location:** `~/Downloads/FACompute/Output/` (exists ONLY at runtime, NOT in testdata)

#### Output/Parsed/ (from `tax vested parse`)
- **`trades.csv`** - Buy/sell transactions extracted from vested.xlsx
- **`dividends.csv`** - Dividend records extracted from vested.xlsx
- **`interest.csv`** - Interest records extracted from vested.xlsx

#### Output/Computed/ (from `tax compute`)
- **`gains.csv`** - Capital gains computed using FIFO algorithm against trades

#### Output/YearEndBalance/ (Year-end snapshots)
- **`accounts_YYYY.csv`** - Portfolio snapshot at December 31st, YYYY
  - Computed during tax computation
  - Represents all holdings and their valuations
  - **Becomes Layer 1 input for next year's computation**
  - Example: `accounts_2024.csv` becomes the starting point for computing 2025 gains

#### Output/Reports/ (Final ITR reports)
- **`tax_summary_YYYY.xlsx`** - Final tax report
  - Contains all INR-converted values
  - Organized by income type and asset
  - Ready for ITR filing (Schedule FA, FSI, etc.)

### Data Flow: How Layers Connect

```
vested.xlsx (Layer 1: User Input)
    ↓
    ├─→ [tax vested parse]
    │   ↓
    │   Output/Parsed/
    │   ├── trades.csv
    │   ├── dividends.csv
    │   └── interest.csv
    │
    ├─→ accounts_2023.csv (Layer 3 from prior year)
    ├─→ Data/Tickers/*.json (Layer 2)
    ├─→ Data/Reference/sbi_rates.csv (Layer 2)
    │
    └─→ [tax compute]
        ↓
        Output/YearEndBalance/
        ├── accounts_2024.csv ← becomes Layer 1 input for 2025 computation
        │
        Output/Computed/
        └── gains.csv
        │
        Output/Reports/
        └── tax_summary_2024.xlsx ← ready for ITR filing
```

### Bootstrap Scenario: First Year (2022)

For the initial year with no prior portfolio:

1. System starts with empty portfolio (no `accounts_2021.csv`)
2. Processes `vested.xlsx` to extract 2022 transactions
3. Computes `accounts_2022.csv` as the first year-end balance
4. This becomes the starting point for 2023 computation

### Year-to-Year Continuation

For subsequent years:

1. Prior year's `accounts_YYYY.csv` (Layer 3 output) is manually moved to `Input/` (Layer 1)
2. New `vested.xlsx` for current year is placed in `Input/`
3. System processes and generates new `accounts_YYYY+1.csv` in `Output/YearEndBalance/`
4. Cycle repeats annually

### Why Three Layers?

- **Data Integrity:** Immutable Input and Data prevent accidental corruption
- **Reproducibility:** Same inputs always produce identical outputs
- **Auditability:** Clear separation shows what changed, when, and why
- **Correctness:** Output never contaminates Input during computation
- **Performance:** Cached external data (tickers, FX rates) reduces API calls
- **Maintainability:** Each layer has a clear purpose and ownership

---

## System Overview for FA Reporting (Conceptual)

*(This section provides a high-level conceptual overview of how the system components interact to generate the tax summary. Detailed implementation specifics of individual Go modules are beyond this scope but can be found within the respective code.)*

The system operates by:

1.  **Data Ingestion:**
     *   Reading user-provided CSV files containing brokerage transactions (buys/sells), dividend records, interest records, and potentially prior year-end account balances. (Example: `trades.csv`, `dividends.csv`, `interest.csv`, `accounts.csv`).
     *   Fetching historical daily stock prices for relevant U.S. tickers from external financial data providers (e.g., Yahoo Finance). This data is typically cached locally to optimize performance and reduce API calls (e.g., in `~/Downloads/Tickers/`).
     *   Loading historical USD-INR exchange rates, specifically SBI TT Buy rates, from a local data store (e.g., `sbi_rates.csv`). This file may need to be periodically updated.

2.  **Data Processing and Calculation (by various managers within the Kohan component):**
    *   **Trade Processing:** Analyzing buy and sell transactions to determine quantities held, holding periods, and USD P&L for capital gains.
    *   **Income Processing:** Parsing dividend and interest records to extract gross amounts and any U.S. tax withheld.
    *   **Valuation Logic:**
        *   Tracking share quantities over the calendar year.
        *   Using historical stock prices to determine USD values at initial acquisition, peak, and year-end dates.
    *   **Currency Conversion:** Applying the appropriate SBI TT Buy rates (based on specific rules for income vs. valuation) to convert all USD amounts (P&L, dividends, interest, asset values) to INR. This involves an `ExchangeManager` that correctly identifies and applies rates, handling cases where exact date rates might be missing.

3.  **Summary Generation:**
    *   Aggregating all computed INR values into a comprehensive `TaxSummary` data structure. This includes lists of INR-converted capital gains, dividends, interest, and asset valuations.
    *   Calculating the "Total gross amount paid/credited" for each asset for Schedule FA.

4.  **Output:**
    *   The primary output is the populated `TaxSummary` object, which can then be used programmatically or formatted for user review to aid in ITR filing.

This conceptual flow allows for modular management of different aspects of tax computation, from data sourcing and cleaning to complex calculations and final currency conversion.

## Initial Value (FirstPosition) Calculation Details

### Understanding FirstPosition

The `FirstPosition` represents the **initial reporting position/value baseline** of a security — the first acquisition date, the net quantity of same-date buys minus sells, and the applicable price (trade execution price for a single first-date BUY, or historical market closing price for multiple first-date trades on the same date). It establishes the baseline for Schedule FA reporting and persists across years as long as holdings remain uninterrupted.

---

### Key Principle: FirstPosition Preservation

**The `FirstPosition` is immutable and anchors to the first acquisition date.**

- **FirstPosition is set ONCE** on the first acquisition date of a security
- **FirstPosition persists UNCHANGED** across years as long as holdings continue with a non-zero quantity at prior year-end (even through quantity changes or buying more shares)
- **Date anchors to the FIRST ACQUISITION DATE** — if first-date trades net to zero, the date is preserved with zero quantity and zero price; later dates never replace it
- **Quantity is the NET of same-date BUYs minus SELLs** on the first acquisition date
- **Price rule:**
  - **Single first-date BUY:** trade execution price is used as the FirstPosition price
  - **Multiple first-date trades** (multiple BUYs, or BUYs and SELLs on the same date): historical market closing price (via TickerManager.GetPrice) on the first acquisition date is used instead
- **Year-end carry-over requires prior year-end Account.Quantity > 0:** If the prior year-end account shows Quantity == 0, any OriginDate, OriginQty, and OriginPrice metadata is stale historical metadata and must not preserve the old FirstPosition into the next year
- **FirstPosition RESETS** when a position is completely liquidated to 0 quantity at year-end:
  - A new purchase in the subsequent year establishes the new FirstPosition (date, quantity, and applicable price)
  - If no subsequent-year purchase occurs, the squared-off ticker is absent from that year's valuation/Schedule FA output
- **Same-year liquidation retains FirstPosition:** Liquidation and re-acquisition within the same calendar year preserves the original FirstPosition for that year's valuation; the reset takes effect only at the following year boundary
- For Schedule FA reporting, this provides a consistent initial value baseline across years

---

### Scenarios:

#### Scenario 1: Carry-Over from Prior Year (Typical Case)

Refer to the **Key Principle** above for carry-over rules. **Example:**
  - 2021 March 5: BUY 50 AAPL @ $130/share
  - 2022 year-end: Still holding 50 shares (market value $160/share)
  - 2023 FirstPosition: (50 qty, $130.00 price, 2021-03-05 date)
  - SBI Rate on 2021-03-05: 74.00 INR/USD
  - INRValue = 50 × $130.00 × 74.00 = **₹481,000**

#### Scenario 2: Fresh Acquisition (First Purchase of Year)

Refer to the **Key Principle** for acquisition date and price rules. **Example:**
  - 2024 Jan 15: BUY 10 AAPL @ $175/share
  - 2024 FirstPosition: (10 qty, $175.00 price, 2024-01-15 date)
  - SBI Rate on 2024-01-15: 83.00 INR/USD
  - INRValue = 10 × $175.00 × 83.00 = **₹145,250**

**Note — Zero-Net First Date:** If the aggregated trades on the first acquisition date net to zero quantity (buys equal sells), the FirstPosition preserves that date with zero quantity and zero price. A later acquisition date in the same year does **not** replace this FirstPosition.

#### Scenario 3: Complete Liquidation & Re-acquisition in Subsequent Year

Per the **Key Principle**, a position liquidated to 0 at year-end resets its `FirstPosition`. Any stale origin metadata on the zero-quantity account must not carry forward — the ticker starts fresh (or is absent) in the next year, depending on whether a new purchase occurs.

**Scenario 3A: Liquidation at Year-End, Re-acquisition in Next Year**

| Year | Date | Transaction | Quantity | Price | Balance | FirstPosition Status |
|------|------|-------------|----------|-------|---------|----------------------|
| 2024 | 2024-01-15 | BUY 10 AAPL | 10 | $170 | 10 shares | FirstPosition = (10 qty, $170.00, 2024-01-15, SBI: 83.00) → ₹141,100 |
| 2024 | 2024-05-20 | SELL 10 AAPL | -10 | $185 | **0 shares** | Position completely liquidated by year-end |
| 2024 | 2024-12-31 | Year-End | - | - | 0 shares | **2024 Schedule FA:** No AAPL entry (quantity = 0) |
| 2025 | 2025-03-10 | BUY 5 AAPL | 5 | $180 | 5 shares | **FirstPosition RESETS** = (5 qty, $180.00, 2025-03-10, SBI: 81.00) → ₹72,900 |
| 2025 | 2025-12-31 | Year-End | - | $190 | 5 shares | YearEndPosition = (5 qty, $190, 2025-12-31, SBI: 82.50) → ₹79,125 |

**Schedule FA Reporting:**
- **2024:** No AAPL entry in Schedule FA (completely liquidated)
- **2025 AAPL Holding:**
  - Initial Value: ₹72,900 (reflects Mar 10, 2025 re-acquisition)
  - Peak Value: Maximum INR value across all days in 2025
  - Year-End Value: ₹79,125

---

**Scenario 3B: Liquidation & Re-acquisition Within Same Year (FirstPosition Remains Unchanged)**

**Important:** If a position is completely sold and then re-purchased **within the same calendar year**, the `FirstPosition` remains anchored to the **original first acquisition date of that year**, NOT the re-acquisition date.

| Date | Transaction | Quantity | Price | Balance | FirstPosition Status |
|------|-------------|----------|-------|---------|----------------------|
| 2024-01-15 | BUY 10 AAPL | 10 | $170 | 10 shares | FirstPosition = (10 qty, $170.00, 2024-01-15, SBI: 83.00) → ₹141,100 |
| 2024-05-20 | SELL 10 AAPL | -10 | $185 | **0 shares** | Position liquidated mid-year |
| 2024-08-10 | BUY 5 AAPL | 5 | $180 | 5 shares | **FirstPosition REMAINS** = (10 qty, $170.00, 2024-01-15, SBI: 83.00) → ₹141,100 |
| 2024-12-31 | Year-End | - | $190 | 5 shares | YearEndPosition = (5 qty, $190, 2024-12-31, SBI: 82.50) → ₹79,125 |

**Schedule FA Reporting for 2024:**
- **Initial Value:** ₹141,100 (original Jan 15 acquisition, not the Aug 10 re-purchase)
- **Peak Value:** Maximum INR value across all days in 2024
- **Year-End Value:** ₹79,125

**Tax Implications:**
- The Jan 15 purchase and May 20 sale are treated as a **complete transaction** - reported separately as capital gains/losses
- The Aug 10 re-purchase is treated as a **new position** for 2024 reporting, but inherits the original FirstPosition from Jan 15
- Schedule FA for 2024 reflects the Jan 15 acquisition as the initial value baseline
- At year-end 2024, the holding consists of 5 shares from Aug 10, but Schedule FA still anchors to Jan 15 (the original acquisition within that year)

---

## Peak Balance Calculation Details

### Finding Peak Balance Value (Line 124)

The "Peak Balance Value" reported in Schedule FA is the highest INR value of the asset holding during the calendar year. The system evaluates `(Quantity_on_Day_X * USD_Market_Price_on_Day_X) * SBI_TT_Buy_Exchange_Rate_on_Day_X` for each day to find this peak.

**Daily Evaluation Mechanism:**

The system performs daily INR valuation throughout the calendar year, considering simultaneous fluctuations in:
- The asset's USD market price
- The USD-INR exchange rate

**Calculation Process:**
1. **Daily Quantity Timeline:** Tracks quantity held on each day, accounting for all buy/sell trades
2. **Daily Market Data:** For each day, retrieves:
   - Market price (if exact date unavailable, uses closest previous available close)
   - Exchange rate (if exact date unavailable, uses closest previous available rate)
3. **Daily INR Valuation:** For each day with holdings: `INR_Value = Daily_Quantity × USD_Price × Exchange_Rate`
4. **Peak Identification:** The maximum INR value across all days in the calendar year becomes the "Peak Balance Value". When two or more days produce exactly equal maximum INR values, the earliest date encountered is retained as the peak (the comparison uses strict greater-than, not greater-than-or-equal). This applies only to exact floating-point equality — values that differ by any amount, however small, are not treated as ties.

This approach ensures the reported peak reflects the true highest INR valuation, capturing scenarios where exchange rate movements may dominate price movements or vice versa.

## Stock Split Handling

Yahoo split events change share quantity on their effective UTC calendar date; historical Yahoo closes are reconstructed to that date's actual share basis. Daily reports use end-of-day sequencing (the split is applied before same-day trades are processed), while intraday handling is intentionally unsupported.

## Disclaimer

*This system and its documentation are for informational purposes only and should not be considered as financial or legal advice. Users are strongly advised to consult with a qualified Chartered Accountant (CA) for validation of the data and for professional advice regarding their specific tax filing requirements and financial matters.*