package clients_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/amanhigh/go-fun/common/clients"
	"github.com/amanhigh/go-fun/models/common"
	"github.com/amanhigh/go-fun/models/config"
	"github.com/amanhigh/go-fun/models/fun"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("FunAppClient ListStudent Pagination", func() {
	var (
		ctx        = context.Background()
		server     *httptest.Server
		client     *clients.FunClient
		captured   url.Values
		listErr    common.HttpError
		studentIDs []string
	)

	BeforeEach(func() {
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			captured = r.URL.Query()
			studentIDs = append(studentIDs, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		DeferCleanup(server.Close)
		client = clients.NewFunAppClient(server.URL, config.DefaultHttpConfig)
	})

	Context("with unset limit", func() {
		BeforeEach(func() {
			_, listErr = client.StudentService.ListStudent(ctx, fun.StudentQuery{
				Pagination: common.Pagination{Offset: 0, Limit: 0},
			})
		})

		It("should omit the limit query parameter", func() {
			Expect(listErr).ToNot(HaveOccurred())
			Expect(studentIDs).To(HaveLen(1))
			_, hasLimit := captured["limit"]
			Expect(hasLimit).To(BeFalse())
			Expect(captured.Get("offset")).To(Equal("0"))
		})
	})

	Context("with explicit limit", func() {
		BeforeEach(func() {
			_, listErr = client.StudentService.ListStudent(ctx, fun.StudentQuery{
				Pagination: common.Pagination{Offset: 2, Limit: 5},
			})
		})

		It("should send the explicit limit", func() {
			Expect(listErr).ToNot(HaveOccurred())
			Expect(captured.Get("limit")).To(Equal("5"))
			Expect(captured.Get("offset")).To(Equal("2"))
		})
	})
})
