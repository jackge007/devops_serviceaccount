package main

import (
	"bytes"
	"fmt"

	"devops.ai/serviceaccount"
)

func main() {
	serviceAccountList := []byte(`
		{"data":[
			{
			"Name":"service account ABC",
			"Description":"service account A Desc",
			"ExpirationDate":"20261105",
			"UserName": "svc-account-1"
			},
			{
			"Name": "service account EFG",
			"Description": "service account X Desc",
			"ExpirationDate":"20260328",
			"UserName": "svc-account-2"
			},
			{
			"Name": "service account HIJ",
			"Description": "service account X Desc",
			"ExpirationDate":"20260329",
			"UserName": "svc-account-3"
			},
			{
			"Name": "service account OPQ",
			"Description": "service account X Desc",
			"ExpirationDate":"20260330",
			"UserName": "svc-account-4"
			},
			{
			"Name": "service account XYZ",
			"Description": "service account B Desc",
			"ExpirationDate":"20251125",
			"UserName": "svc-account-5"
			}
		]}
	`)

	var inBuf = bytes.NewReader(serviceAccountList)
	var outBuf bytes.Buffer

	processor := serviceaccount.NewProcessor().SetThresholds(1<<20, 100<<20)
	if err := processor.Process(inBuf, &outBuf); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println(outBuf.String())

}
