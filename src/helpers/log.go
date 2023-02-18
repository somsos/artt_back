package helpers

import (
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"
)

type MyFormatter struct {
	logrus.TextFormatter
}

func (f *MyFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	// this whole mess of dealing with ansi color codes is required if you want the colored output otherwise you will lose colors in the log levels
	var levelColor int
	switch entry.Level {

	case logrus.DebugLevel, logrus.TraceLevel:
		levelColor = 37 // gray
		break

	case logrus.WarnLevel:
		levelColor = 33 // yellow
		break

	case logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		levelColor = 31 // red
		break

	default:
		levelColor = 36 // blue
	}
	return []byte(fmt.Sprintf("[\x1b[%dm%s\x1b[0m][%s] - %s\n",
		levelColor,
		strings.ToUpper(entry.Level.String()[0:4]),
		entry.Time.Format(f.TimestampFormat),
		entry.Message,
	)), nil
}
