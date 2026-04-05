//go:build js && wasm
// +build js,wasm

package main

import (
	"fmt"
	"math"
	"syscall/js"
)

var counter int

func getPythagorean(_ js.Value, args []js.Value) any {
	a := args[0].Float()
	b := args[1].Float()

	return math.Sqrt(a*a + b*b)
}

func getCurrentTime(this js.Value, args []js.Value) any {
	return js.Global().Get("Date").New().Call("toISOString")
}

func hello(_ js.Value, args []js.Value) any {
	name := args[0].String()
	fmt.Println("Hello, " + name + "!")
	return nil
}

func increment(_ js.Value, args []js.Value) any {
	counter++
	updateDisplay()
	return nil
}

func decrement(_ js.Value, args []js.Value) any {
	counter--
	updateDisplay()
	return nil
}

func updateDisplay() {
	document := js.Global().Get("document")
	display := document.Call("getElementById", "counter-display")
	display.Set("innerText", fmt.Sprintf("Counter: %d", counter))
}

func main() {
	js.Global().Set("greet", js.FuncOf(hello))
	fmt.Println("Hello WebAssembly!")

	js.Global().Set("getCurrentTime", js.FuncOf(getCurrentTime))

	js.Global().Set("getPythagorean", js.FuncOf(getPythagorean))

	document := js.Global().Get("document")
	incrementBtn := document.Call("createElement", "button")
	incrementBtn.Set("innerText", "Increment")
	incrementBtn.Call("addEventListener", "click", js.FuncOf(increment))

	decrementBtn := document.Call("createElement", "button")
	decrementBtn.Set("innerText", "Decrement")
	decrementBtn.Call("addEventListener", "click", js.FuncOf(decrement))

	// Create display element
	display := document.Call("createElement", "div")
	display.Set("id", "counter-display")
	display.Set("innerText", "Counter: 0")

	// Append body
	body := document.Call("querySelector", "body")
	body.Call("appendChild", incrementBtn)
	body.Call("appendChild", decrementBtn)
	body.Call("appendChild", display)

	select {}
}
