package call

import (
	"checkdirand7z/learn"

	"git.shiyou.kingsoft.com/go/log"
)

func init() {
	log.Info("init - call")
}

func Do() {
	log.Info("Do - call")
	learn.Do()
}
