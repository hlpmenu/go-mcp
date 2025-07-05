package stdout

import (
	"encoding/json"
	"os"
)

var Enc *json.Encoder

func Init() {
	Enc = json.NewEncoder(os.Stdout)
}
