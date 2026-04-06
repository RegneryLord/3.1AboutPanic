// — Попробуйте все по очереди: 

// 1.Поделить на ноль 
// 2.Записать в nil-мапу 
// 3.Обращение к N+1-му элементу слайса при длине слайса N 
// 4.Самому устроить панику 
// — каждый раз смотреть, что выводится на консоль 
// — постараться отвлечь панику

// defer func(){
// 	p:=recover()
// 	if p!=nil{
// 		fmt.Println("Была поймана паника", p)
// 	}
// }() - это все необходимо, чтобы была возможность отслеживать паники, при тестировании кода, и при исправлении обращать на них внимание
//+чтобы не запороть работу приложение при тестировании.

package main

import "fmt"

func main() {
	//one()
	//two()
	three()
	//four()
}

func one(){
	defer func(){
	p:=recover()
	if p!=nil{
		fmt.Println("Была поймана паника", p)
	}
}()
	a := 10
	d := 0
	z := a / d
	fmt.Println(z)
}

func two(){
	defer func(){
	p:=recover()
	if p!=nil{
		fmt.Println("Была поймана паника", p)
	}
}()
	m := map[string]int{}//это обычная мапа, не nil мапа. 
	var n map[string]int
	n["new"]=2
	m["key"]=12
	fmt.Println(n)
	fmt.Println(m)
	
	
}

func three(){
	defer func(){
	p:=recover()
	if p!=nil{
		fmt.Println("Была поймана паника", p)
	}
}()
	slice:=[]int{1,5,78}
	fmt.Println(slice[3])
}

func four (){
	defer func(){// механизм defer с анонимной функцией.
		p:=recover()//defer означает, что функция, переданная ему, выполнится после завершения функции four()
		if p!=nil{
			fmt.Println("была паника", p)//Произошла паника. p:=recover() идет после функции, если происходит паника (ошибка), то выводится 
			//значение recover 
		}
	}()
	fmt.Println("Самостоятельно вызываем панику:")
    panic("Это моя паника!")
}

