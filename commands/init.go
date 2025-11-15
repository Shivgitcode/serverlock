package commands

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/shivgitcode/sl/internals"
	"github.com/spf13/viper"
)





func InitCommand(values[]string){
	initCmd:=flag.NewFlagSet("init",flag.ContinueOnError)

	err:=initCmd.Parse(values)

	internals.Check(err)
	
	home,_:=os.UserHomeDir()
	configDirPath:=filepath.Join(home,".sl")
	configFilePath:=filepath.Join(configDirPath,"config.json")

	os.MkdirAll(configDirPath,0755)

	

	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath(configDirPath)
	viper.OnConfigChange(func(e fsnotify.Event){
		fmt.Println("Config File Changed:",e.Name)
	})
	viper.WatchConfig()
	err=viper.ReadInConfig()

	if err==nil{
		fmt.Println("File already initialised at",configDirPath)
		return
	}
	viper.Set("keysRepo","")
	viper.Set("localKeyDir",configDirPath)
	viper.SetConfigFile(configFilePath)
	viper.WriteConfig()


	

	fmt.Println("Config initialised at ",configDirPath)





}