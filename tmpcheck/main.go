package main

import (
	"fmt"
	"os"

	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/ask"
	"github.com/mikachu1302/pkv-beihilfe-tracker/internal/model"
)

func main() {
	s := &model.Settings{Payers: []model.Payer{
		{ID: "beihilfe-bund", Kind: model.Beihilfe, Name: "Beihilfe Bund"},
		{ID: "pkv", Kind: model.PKV, Name: "Muster KV"},
	}}
	os.WriteFile(os.Args[1], ask.Schema(s), 0o644)
	fmt.Println("schema written")
}
