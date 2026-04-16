package main

import (
	"fmt"
	"practice_git/feature1"
	"practice_git/feature_postgres/simple_connection"
)

func main() {
	fmt.Println("Hey!")
	feature1.Feature1()
	simple_connection.CheckConnection()
}
