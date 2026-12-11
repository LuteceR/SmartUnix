package main

import (
	"fmt"
	"os"

	"github.com/LuteceR/SmartUnix/config"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("Error at reading config file, %v", err))
	}

}
