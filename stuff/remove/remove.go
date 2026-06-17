package remove

import (
	"fmt"
	"serker/stuff/config"
)

func Remove(packageName string) {
	config.RemovePackage(packageName)
	fmt.Printf("package (%s) trashed 🚮\n", packageName)
}
