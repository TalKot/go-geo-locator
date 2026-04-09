package main

import (
	"geo-locator/bootstrap"
	"geo-locator/logger"
)

func main() {
	bootstrap.Run(logger.New())
}
