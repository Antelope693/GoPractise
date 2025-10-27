package main

import (
	"fmt"
	"strconv"
)

func main() {
	//1、string转换成整型

	str := "123456"

	fmt.Printf("值：%v 类型 %T \n",str,str)

	num1,_ := strconv.ParseInt(str,10,64)
	fmt.Printf("值：%v 类型 %T \n",num1,num1)

	//2、string转换成浮点型
	str = "123.456"
	num2,_ := strconv.ParseFloat(str,64)
	fmt.Printf("值：%v 类型 %T \n",num2,num2)


/* 	PS D:\work\go\06typeconvert\03stringtoothers> go run main.go
值：123456 类型 string 
值：123456 类型 int64 
值：123.456 类型 float64 */

}