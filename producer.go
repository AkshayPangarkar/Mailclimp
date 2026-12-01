package main

import (
	"encoding/csv"

	"os"
)

func loadRecipent(filepath string,ch chan Recipient) error {
	defer close(ch)
	f,err :=os.Open(filepath)  
	if err!=nil{
		return  err
	} 

	defer f.Close()

	r:=csv.NewReader(f)
	records,err:=r.ReadAll()
	if err!=nil{
		return  err
	}

	for _,record:=range records[1:]{
	
		// send->consumer->channel
		ch<-Recipient{
			Name: record[0],
			Email: record[1],
		}//block untill some receive ths data

	}
	return  nil
}

// error : in the golang we dont throw the error we return the error
// os packe=age is used to oprn,read,edit fle and return the file pointer and error