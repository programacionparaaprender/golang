package main

import (
	"fmt"
)

func addeven2(){
	for n:=1; n<=10;n++{
		if n%2 == 0 {
			fmt.Println(n)
		}
	}
}

func addeven(){
	for n:=1; n<=10;n++{
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}

func loop6()  {
	for i:=1; i<=11;i++{
		if(i < 7){
			for j:=1; j<=i;j++{
			  fmt.Print("* ")
		    }
	    } else {
			x:=(i - 6) * 2
			for j:=i; j>x; j--{
				fmt.Print("* ")
			}
		}
		fmt.Println()
	}
}


func loop5()  {
	for i:=9; i>=1;i--{
		for j:=3; j<=i;j++{
			fmt.Print("* ")
	    }
		fmt.Println()
	}
}

func loop4()  {
	for i:=1; i<=9;i++{
		for j:=3; j<=i;j++{
			fmt.Print("* ")
	    }
		fmt.Println()
	}
}

func loop3()  {
	for i:=3; i<=7;i++{
		if i == 4 {
			continue
		}
		fmt.Println(i)
	}
}

func loop2()  {
	for i:=3; i<=7;i++{
		if i == 4 {
			break
		}
		fmt.Println(i)
	}
}

func loop1()  {
	for i:=3; i<=7;i++{
		fmt.Println(i)
	}
}
