package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	
	result := generateRandomElements(0)
	if len(result) !=0{
	t.Errorf("ожидался пустой слайс, получили %v",result)
	}


	result = generateRandomElements(-4)
	if len(result) !=0{
	t.Errorf("ожидался пустой слайс, получили %v",result)
	}

	result = generateRandomElements(3)
	if len(result) !=3 {
	t.Errorf("ожидался слайс размером 3, получили %v",len(result))
	}
}

func TestMaximum(t *testing.T){
	
	result:= maximum([]int{}) 

	if result != 0 {
		t.Errorf("ожидался пустой слайс, получили %v", result)
	}

	result = maximum([]int{22}) 
		if result != 22 {
			t.Errorf("ожидалось 22, получили %v", result)
		}
	

	result = maximum([]int{22, 11, 9})
		if result != 22 {
			t.Errorf("ожидалось 22, получили %v", result)
		}
	
}