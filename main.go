package main

import (
	"fmt"

	"github.com/naman0519/discord-ping/bot"
	config "github.com/naman0519/discord-ping/confing"
)

func main() {
	err := config.ReadConfig()

	if err != nil {
		fmt.Println(err.Error())
		return
	}

	bot.Start()

	<-make(chan struct{})
	return

}
