package util_test

import (
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/amanhigh/go-fun/common/util"
	"github.com/gin-gonic/gin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type unwrapTestRequest struct {
	Name string `json:"name"`
}

var _ = Describe("UnwrapRequest", func() {
	var (
		recorder      *httptest.ResponseRecorder
		callbackCount int
		request       unwrapTestRequest
	)

	newContext := func(body string) *gin.Context {
		recorder = httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		ctx.Request.Header.Set("Content-Type", "application/json")
		return ctx
	}

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)
		callbackCount = 0
		request = unwrapTestRequest{}
	})

	callback := func(_ *gin.Context) {
		callbackCount++
	}

	Context("with a valid JSON body", func() {
		var ctx *gin.Context

		BeforeEach(func() {
			ctx = newContext(`{"name":"Ada"}`)
			util.UnwrapRequest(ctx, &request, nil, nil, callback)
		})

		It("invokes the callback once", func() {
			Expect(callbackCount).To(Equal(1))
			Expect(request.Name).To(Equal("Ada"))
			Expect(recorder.Code).To(Equal(http.StatusOK))
		})
	})

	Context("with a malformed JSON body", func() {
		var ctx *gin.Context

		BeforeEach(func() {
			ctx = newContext(`{invalid`)
			util.UnwrapRequest(ctx, &request, nil, nil, callback)
		})

		It("returns HTTP 400 and does not invoke the callback", func() {
			Expect(recorder.Code).To(Equal(http.StatusBadRequest))
			Expect(callbackCount).To(Equal(0))
		})
	})
})
