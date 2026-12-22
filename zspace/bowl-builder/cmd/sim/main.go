package main

import (
	"fmt"
	// "zspace/bowl-builder/bowlbuilder"
	"zspace/bowlbuilder/bowlbuilder"
)

func main(){
	dispensers:=[]bowlbuilder.Dispenser{
		{ID: "D1", Ingredient: "Rice", TempC: 62.0, HumidityPct: 40.0, RemainingG: 1200},
		{ID: "D2", Ingredient: "Chicken", TempC: 4.5, HumidityPct: 55.0, RemainingG: 900},
		{ID: "D3", Ingredient: "Greens", TempC: 3.8, HumidityPct: 70.0, RemainingG: 500},
	}
	bot:=bowlbuilder.NewBowlBuilder("bb-01",dispensers)
	bot.LastPortionG["Rice"]=150
	if grams,ok:=bot.LastPortionG["Dressing"];!ok{
		fmt.Println("No Dressing dispensed yet")
	}else{
		fmt.Printf("Last Dressing Portion:%.1fg\n",grams)
	}
	fmt.Printf("%+v\n",bot)
}