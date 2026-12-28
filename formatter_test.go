package prefixed_test

import (
	. "github.com/x-cray/logrus-prefixed-formatter"

	"github.com/sirupsen/logrus"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Formatter", func() {
	var formatter *TextFormatter
	var log *logrus.Logger
	var output *LogOutput

	BeforeEach(func() {
		output = new(LogOutput)
		formatter = new(TextFormatter)
		log = logrus.New()
		log.Out = output
		log.Formatter = formatter
		log.Level = logrus.DebugLevel
	})

	Describe("logfmt output", func() {
		It("should output simple message", func() {
			formatter.DisableTimestamp = true
			log.Debug("test")
			Ω(output.GetValue()).Should(Equal("level=debug msg=test\n"))
		})

		It("should output message with additional field", func() {
			formatter.DisableTimestamp = true
			log.WithFields(logrus.Fields{ "animal": "walrus" }).Debug("test")
			Ω(output.GetValue()).Should(Equal("level=debug msg=test animal=walrus\n"))
		})
	})

	Describe("Formatted output", func() {
		It("should output formatted message", func() {
			formatter.DisableTimestamp = true
			formatter.ForceFormatting = true
			log.Debug("test")
			Ω(output.GetValue()).Should(Equal("DEBUG test\n"))
		})
		It("should quote empty fields when requested", func() {
			formatter.DisableTimestamp = true
			formatter.ForceFormatting = true
			formatter.QuoteEmptyFields = true
			log.WithFields(logrus.Fields{"prefix": "main", "empty": "", "number": 0, "text": "a b"}).Debug("test")
			Ω(output.GetValue()).Should(Equal("DEBUG main: test empty=\"\" number=0 text=a b\n"))
		})

		It("should use the configured quote character for empty fields", func() {
			formatter.DisableTimestamp = true
			formatter.ForceFormatting = true
			formatter.QuoteEmptyFields = true
			formatter.QuoteCharacter = "'"
			log.WithField("empty", "").Debug("test")
			Ω(output.GetValue()).Should(Equal("DEBUG test empty=''\n"))
		})

		It("should leave empty fields unquoted by default", func() {
			formatter.DisableTimestamp = true
			formatter.ForceFormatting = true
			log.WithField("empty", "").Debug("test")
			Ω(output.GetValue()).Should(Equal("DEBUG test empty=\n"))
		})
	})

	Describe("Theming support", func() {

	})
})
