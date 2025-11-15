package main

import (
	"fmt"
	"os"

	"github.com/shivgitcode/sl/commands"
)



func main(){
	if len(os.Args)<2{
		fmt.Println("welcome to sl")
		return
	}

	command:=os.Args[1]
	args:=os.Args[2:]

	switch command{
	case "init":
		commands.InitCommand(args)
	case "add":
		commands.AddConfig(args)
	}




}