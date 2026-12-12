package main
import ("encoding/json";"fmt";"os";"github.com/mikachu1302/pkv-beihilfe-tracker/internal/model")
func main() {
	raw, _ := os.ReadFile(`C:\Ablage\beihilfe\daten\einstellungen.json`)
	var env struct{ Data json.RawMessage `json:"data"` }
	json.Unmarshal(raw, &env)
	var s model.Settings
	err := json.Unmarshal(env.Data, &s)
	fmt.Println("err:", err, "personen:", len(s.Personen))
	for _, p := range s.Personen { fmt.Printf("%q %v\n", p.Name, p.Shares) }
}
