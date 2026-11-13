package tests

import (
	"fmt"
	"log"
	"testing"
	"worker/config"
)

var cfg *config.Main

func init() {
	var err error
	cfg, err = config.Load()
	if err != nil {
		fmt.Println(err)
		log.Fatal("Can't load config variables")
	}
}

func TestMain(t *testing.T) {

}
