package internals

import (
	"os"
	"path/filepath"
	"github.com/fatih/color"
)


func Check(e error){
	if e!=nil{
		color.Red(e.Error())
		return
	}
}

func ConfigFilePath() (string,string){
	home,_:=os.UserHomeDir()
	configDirPath:=filepath.Join(home,".sl")
	configFilePath:=filepath.Join(configDirPath,"config.json")

	return configDirPath,configFilePath


}

