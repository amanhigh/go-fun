package util_test

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/amanhigh/go-fun/common/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var _ = Describe("DbResolver", func() {
	var (
		interval   = time.Millisecond * 50
		pingTable  = "test"
		err        error
		connErr    = net.InvalidAddrError("Test")
		policy     *util.FallBackPolicy
		db         *sql.DB
		gormDB     *gorm.DB
		mock       sqlmock.Sqlmock
		queryRegex = fmt.Sprintf("SELECT count.*%s.*", pingTable)
	)
	BeforeEach(func() {
		/* Mock DB */
		db, mock, err = sqlmock.New()
		Expect(err).ToNot(HaveOccurred())

		/* Gorm With Gorm DB */
		gormDB, err = gorm.Open(mysql.New(mysql.Config{
			Conn:                      db,
			SkipInitializeWithVersion: true,
		}), &gorm.Config{})
		Expect(err).ToNot(HaveOccurred())

		policy = util.NewFallBackPolicy(gormDB, interval, pingTable)
	})

	AfterEach(func() {
		defer db.Close()
	})

	It("should build", func() {
		Expect(policy).To(Not(BeNil()))
	})

	Context("Default Pool", func() {
		It("should be PRIMARY", func() {
			Expect(policy.GetPool()).To(Equal(util.POOL_PRIMARY))
		})

		Context("On Valid Error", func() {
			BeforeEach(func() {
				policy.ReportError(connErr)
				mock.ExpectQuery(queryRegex).WillReturnError(connErr)
			})

			It("should be FALLBACK", func() {
				Consistently(policy.GetPool).Should(Equal(util.POOL_FALLBACK))
			})

			Context("Post Recover", func() {
				BeforeEach(func() {
					mock.ExpectQuery(queryRegex).WillReturnRows(sqlmock.NewRows([]string{"5"}))
				})

				It("should be PRIMARY", func() {
					Eventually(policy.GetPool).Should(Equal(util.POOL_PRIMARY))
				})
			})
		})

		Context("Saturated error channel", func() {
			var done chan struct{}

			BeforeEach(func() {
				done = make(chan struct{})
				go func() {
					defer close(done)
					for range 10 {
						policy.ReportError(connErr)
					}
				}()
				mock.ExpectQuery(queryRegex).WillReturnError(connErr)
			})

			It("should not block when flooding errors and should fall back", func() {
				Eventually(done).Should(BeClosed())
				Consistently(policy.GetPool).Should(Equal(util.POOL_FALLBACK))
			})
		})

		Context("Concurrent GetPool", func() {
			var results []int

			BeforeEach(func() {
				policy.ReportError(connErr)
				mock.ExpectQuery(queryRegex).WillReturnError(connErr)

				results = make([]int, 20)
				var wg sync.WaitGroup
				wg.Add(20)
				for i := range 20 {
					go func(idx int) {
						defer wg.Done()
						results[idx] = policy.GetPool()
					}(i)
				}
				wg.Wait()
			})

			It("should return valid pool indexes and fall back", func() {
				for _, result := range results {
					Expect(result).To(SatisfyAny(Equal(util.POOL_PRIMARY), Equal(util.POOL_FALLBACK)))
				}
				Consistently(policy.GetPool).Should(Equal(util.POOL_FALLBACK))
			})
		})

		Context("Should Remain Primary", func() {
			AfterEach(func() {
				Consistently(policy.GetPool).Should(Equal(util.POOL_PRIMARY))
			})

			It("on nil error", func() {
				policy.ReportError(nil)
			})

			It("on non net error", func() {
				policy.ReportError(errors.New("Some Error"))
			})
		})
	})
})
