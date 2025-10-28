package main

import (
	"checkdirand7z/call"
	"checkdirand7z/learn"
	"checkdirand7z/pkg"

	"fmt"
	"os"
	"os/exec"

	"git.shiyou.kingsoft.com/go/log"
)

func init() {
	log.Info("init - main")
}

func main() {

	// log 的全局初始化
	err := log.SetupGlobalLogger(
		log.WithFileName("./checkdirand7z.log"),
		log.WithLocation(true),
	)
	if err != nil {
		panic(err)
	}

	call.Do()
	learn.Do()

	log.Info("*******************************************")
	log.Info("* The overall task is about to start.     *")
	log.Info("*******************************************")

	s, _ := GetAllFile(".", true)
	nTotalCount := 0
	nSusCount := 0

	for _, name := range s {
		nTotalCount++
		log.Info(fmt.Sprintf("Begin to add [%v - %v] to archive ...", nTotalCount, name))

		// 真正的执行部分
		if true {
			cmd := exec.Command("./7z.exe", "a", fmt.Sprintf("Project_%v.7z", name), name, "-v4480m")
			err = cmd.Run()
			if err != nil {
				log.Error(fmt.Sprintf("Failed to add [%v - %v] to archive. Err = [%v].", nTotalCount, name, err.Error()))
				continue
			}
		}

		nSusCount++
		log.Info(fmt.Sprintf("Succeed to add [%v - %v] to archive.", nTotalCount, name))
	}

	log.Info(
		fmt.Sprintf("All tasks have been completed. The total count of task is %v, including %v successful task and %v failures.",
			nTotalCount,
			nSusCount,
			nTotalCount-nSusCount))
}

func GetAllFile(pathname string, onlyDir bool) ([]string, error) {

	var s []string

	rd, err := os.ReadDir(pathname)
	if err != nil {
		fmt.Println("read dir fail:", err)
		return nil, err
	}

	for _, fi := range rd {
		if !fi.IsDir() && onlyDir {
			continue
		}

		fullName := fi.Name()
		s = append(s, fullName)
	}
	return s, nil
}

func aZip() {
	err := pkg.Compress("", "")
	log.Info(err.Error())

}
