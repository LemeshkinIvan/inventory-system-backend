package main

import (
	"fmt"
	"net/http"
	"os"
	"warehouse_back/internal/boot"
	"warehouse_back/internal/utils"
)

func main() {
	// logger
	if err := utils.NewZapDevelopment(); err != nil {
		fmt.Print("logger init failed")
		print(err.Error())
		os.Exit(-1)
	}

	// cfg
	if err := utils.LoadConfig(); err != nil {
		fmt.Println("config init failed")
		print(err.Error())
		os.Exit(-1)
	}

	// app
	app, err := boot.NewApp()
	if err != nil {
		fmt.Println("config init failed")
		print(err.Error())
		os.Exit(-1)
	}

	utils.Log.Info("app was init")

	// start
	if err := http.ListenAndServe("localhost:3000", app.Router()); err != nil {
		fmt.Println("server init failed")
		print(err.Error())
		os.Exit(-1)
	}
}
