package main

import (
	"fmt"
	"strconv"
)

func main() {
	//1.fmt.Sprintf
	var i int = 100
	var f float64 = 200.5
	var t bool = true
	var b byte = 'A'
 
	str1 := fmt.Sprintf( "%d" , i )
	fmt.Printf("值：%v 类型 %T \n",str1,str1)

	str2 := fmt.Sprintf( "%f" , f )
	fmt.Printf("值：%v 类型 %T \n",str2,str2)

	str3 := fmt.Sprintf( "%t" , t )
	fmt.Printf("值：%v 类型 %T \n",str3,str3)

	str4 := fmt.Sprintf( "%c" , b )
	fmt.Printf("值：%v 类型 %T \n",str4,str4)

/* 	PS D:\work\go\06typeconvert\otherstostring> go run main.go
值：100 类型 string 
值：200.500000 类型 string 
值：true 类型 string
值：A 类型 string */

	//2.strconv.Format
	str5 := strconv.FormatInt(int64(i),10)
	str6 := strconv.FormatFloat(f,'f',4,64)
	str7 := strconv.FormatBool(t)
	//str8 := strconv.FormatByte(b)
	str8 := strconv.FormatInt(int64(b),10)
	fmt.Printf("值：%v 类型 %T \n",str5,str5)
	fmt.Printf("值：%v 类型 %T \n",str6,str6)
	fmt.Printf("值：%v 类型 %T \n",str7,str7)
	fmt.Printf("值：%v 类型 %T \n",str8,str8)
}