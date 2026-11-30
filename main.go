package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main(){
	file, err := os.Open("monkey.txt")

	if err != nil {
		log.Fatalf("error opening file: %v", err)
	}

	defer file.Close()

	// create a scanner to read line by line
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	// check for error that occured during scaning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

}