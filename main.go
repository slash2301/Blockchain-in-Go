package main

import "fmt"

func main() {
	bc := NewBlockchain()

	bc.AddBlock("Adding 1st block to the blockchain")
	bc.AddBlock("Adding 2nd block to the blockchain")

	for _, block := range bc.blocks {
		fmt.Printf("Prev. hash: %x\n", block.PrevBlockHash)
		fmt.Printf("Data: %s\n", block.Data)
		fmt.Printf("Hash: %x\n", block.Hash)
		fmt.Println()
	}
}