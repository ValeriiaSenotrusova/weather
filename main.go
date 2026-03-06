package main

import ("fmt"
"bufio"
"os"
"strings"
"strconv")
type Station struct {
	ID int
	Key string
}
func main(){
	stations:= []Station{
		{1,"airTemp"},
		{2,"airPressure"},
		{7,"precipitation"},
		{11,"windSpeed"},
		{12,"windDirection"},
		{13,"humidity"},
		{14,"dewPoint"},
		{15,"soilMoisture"},
		{22,"cloudCover"},
	}
	base:= make(map[int]string)
	status:= func(){
		for _, s:= range stations{
			base[s.ID]= "NULL"

		}
	}
	status()
	
	fmt.Println("--- Weather Station ---")
	scanner:= bufio.NewScanner(os.Stdin)
	for scanner.Scan(){
		input:=strings.TrimSpace(scanner.Text())
		if input == ""{
			continue
		}
		switch input{
			case "get":
				for _, s:= range stations{
					fmt.Printf("%s:%s\n",s.Key,base[s.ID])
				}
			case "clear":
				status()	
			case "exit":
				fmt.Println("Exiting...")
				return
			default :
				parts := strings.Split(input, ",") // there are input[0] and input[1]
				
				if  len(parts) !=  2{
					continue
				}
				ID,_:= strconv.Atoi(parts[0])

				_,ok:=base[ID]
				if ok != true {
					continue
				}
				base[ID] = strings.TrimSuffix(parts[1], ".0")

				
				
				
		}
	}
}

