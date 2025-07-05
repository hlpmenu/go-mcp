package stdio

import (
	"bufio"
	"encoding/json"
	"errors"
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
	err := Enc.Encode(v)
	if err != nil {
		return errors.New("@stdio.Encode: " + err.Error())
	}
	return nil
}
func InputBytes() []byte {

	return Scanner.Bytes()
}
func InputLen() int {
	return len(Scanner.Bytes())
}
func InputError() error {
	err := Scanner.Err()
	if err != nil {
		return errors.New("@stdio.Scanner.Err: " + err.Error())
	}
	return nil
}

func Init() {
	Enc = json.NewEncoder(os.Stdout)
	Scanner = bufio.NewScanner(os.Stdin)

}
