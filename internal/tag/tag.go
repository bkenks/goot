package tag

import (
	l "charm.land/log/v2"
	"github.com/caarlos0/svu/v3/pkg/svu"
)

func Bump() {
	l.Info(svu.Next())
}
