package main

import (
	"bytes"
	"sync"
	"text/template"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	recipientChannel := make(chan Recipient)

	go func() {
		loadRecipent("./emails.csv", recipientChannel)
	}()

	var wg sync.WaitGroup
	workerCount:=5


	for i:=1;i<=workerCount;i++{
		wg.Add(1)
		go emailWorker(i,recipientChannel,&wg)
	}
	wg.Wait()
	// go emailWorker(1, recipientChannel)
	// time.Sleep(3*time.Second)
}

func executeTemplate(r Recipient)(string,error){
	t,err:=template.ParseFiles("email.tmpl")
	if err!=nil{
		return  "",err
	}

	var tpl bytes.Buffer

	t.Execute(&tpl,r)
	if err!=nil{
		return "",err
	}
	return tpl.String(),nil 
}