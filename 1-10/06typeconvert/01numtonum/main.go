package main

import "fmt"

func main() {

/* 	 var a int8 = 20
	 var b int16 = 40
	 fmt.Println(a + b)
    
	 PS D:\work\go\06typeconvert\01numtonum> go run main.go
# command-line-arguments
.\main.go:9:14: invalid operation: a + b (mismatched types int8 and int16)
 */
    
 var a int8 = 20
 var b int16 = 40
 fmt.Println(int16(a) + b)
 
}