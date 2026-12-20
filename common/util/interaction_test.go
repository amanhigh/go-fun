package util_test

import (
	"os"

	"github.com/amanhigh/go-fun/common/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DisplayMenu", func() {
	var (
		selection int
		chosen    string
		options   []string
	)

	feedInput := func(input string) {
		originalStdin := os.Stdin
		DeferCleanup(func() { os.Stdin = originalStdin })

		reader, writer, err := os.Pipe()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = reader.Close() })

		_, err = writer.WriteString(input)
		Expect(err).NotTo(HaveOccurred())
		Expect(writer.Close()).To(Succeed())

		os.Stdin = reader
	}

	BeforeEach(func() {
		options = []string{"A", "B"}
	})

	Context("with an out-of-range selection", func() {
		BeforeEach(func() {
			feedInput("99\n")
			selection, chosen = util.DisplayMenu("Choose", options)
		})

		It("returns -1 and INVALID", func() {
			Expect(selection).To(Equal(-1))
			Expect(chosen).To(Equal("INVALID"))
		})
	})

	Context("with a valid selection", func() {
		BeforeEach(func() {
			feedInput("2\n")
			selection, chosen = util.DisplayMenu("Choose", options)
		})

		It("returns the chosen option", func() {
			Expect(selection).To(Equal(2))
			Expect(chosen).To(Equal("B"))
		})
	})
})
