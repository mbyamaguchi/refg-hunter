package main

import (
	"fmt"
	"time"
	"strings"
	// "net/http"
	// "io/ioutil"
	"github.com/BurntSushi/toml"
)

type Config struct {
	BaseUrl string `toml:"baseurl"`
	Parent string `toml:"parent"`
	Child string `toml:"child"`
	Location string `toml:"location"`
	FileName string `toml:"filename"`
}

func parseConfig(path string) Config {
	var conf Config
	_, err := toml.DecodeFile(path, &conf)
	if err != nil {
		panic(err)
	}
	return conf
}

func fetchNow(loc string) time.Time {
	location, err := time.LoadLocation(loc)
	if err != nil {
		panic(err)
	}
	return time.Now().In(location)
}

func replaceUrl(url string, nowDate time.Time) string {
	return strings.NewReplacer(
		"yyyy", nowDate.Format("2006"),
		"mm", nowDate.Format("01"),
		"dd", "01", // 月次リリースは月初日付のディレクトリ名で固定
	).Replace(url)
}

func main() {
	defaultConfigPath := "./pombase/pombase.config.toml"
	var conf Config = parseConfig(defaultConfigPath)

	nowDate := fetchNow(conf.Location)
	parentReplaced := replaceUrl(conf.Parent, nowDate)

	fullUrl := fmt.Sprintf("%s/%s/%s/%s", conf.BaseUrl, parentReplaced, conf.Child, conf.FileName)

	fmt.Println(fullUrl)

}
