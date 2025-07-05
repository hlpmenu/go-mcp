package stdio

import (
	"bufio"
	"encoding/json"
	"os"
)

var Enc *json.Encoder
var Scanner *bufio.Scanner

func Scan() bool {
	if Enc == nil {
		Init()
	}
	return Scanner.Scan()
}
func Encode(v any) error {
	if Enc == nil {
		Init()
	}
	return Enc.Encode(v)
}
func InputBytes() []byte {

	return Scanner.Bytes()
}
func InputLen() int {
	return len(Scanner.Bytes())
}
func InputError() error {
	return Scanner.Err()
}

func Init() {
	Enc = json.NewEncoder(os.Stdout)
	Scanner = bufio.NewScanner(os.Stdin)

}
