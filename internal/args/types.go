package args

import (
	"net/url"
	"time"
)

type Args struct {
	Links         []*url.URL
	OutputDirPath string
	HelpMode      bool

	MaxWorkers int
	Timeout    time.Duration
	OneFile    bool
}
