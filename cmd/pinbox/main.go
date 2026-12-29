package main

import (
	"fmt"

	_ "github.com/egoist/mygo" // pin MyGo until the desktop shell lands

	"github.com/Yukiniro/pinbox/internal/version"
)

func main() {
	fmt.Println(version.String())
}
