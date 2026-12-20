package telemetry_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/amanhigh/go-fun/common/telemetry"
	"github.com/gin-gonic/gin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("AccessMetrics", func() {
	var (
		firstLabel  string
		secondLabel string
	)

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)

		firstCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
		firstCtx.Request = httptest.NewRequest(http.MethodGet, "/items/42?limit=5&name=x", nil)
		firstCtx.Params = gin.Params{{Key: "id", Value: "42"}}
		firstLabel = telemetry.AccessMetrics(firstCtx)

		secondCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
		secondCtx.Request = httptest.NewRequest(http.MethodGet, "/items/42?limit=20&name=y", nil)
		secondCtx.Params = gin.Params{{Key: "id", Value: "42"}}
		secondLabel = telemetry.AccessMetrics(secondCtx)
	})

	It("should replace path params and exclude the query string from the label", func() {
		Expect(firstLabel).To(Equal("/items/:id"))
	})

	It("should produce an identical label for the same path with a different query string", func() {
		Expect(secondLabel).To(Equal("/items/:id"))
	})
})
