package main

import (
	"context"
	"fmt"

	"github.com/LittleAksMax/bidscript"
)

const programScript string = `
acos
[0.00, 1.00](+0.05)
[1.00, 2.00](+0.04)
[2.00, 3.00](+0.03)
[3.00, 4.00](+0.02)
[4.00, 5.00](+0.01)
[5.00, 10.00](+0.00)
[10.00, 15.00](-0.01)
[15.00, 20.00](-0.02)
[20.00, 30.00](-0.03)
[30.00, 40.00](-0.04)
[40.00, 50.00](-0.05)
[50.00, 60.00](-0.06)
[60.00, 70.00](-0.07)
[70.00, 80.00](-0.08)
[80.00, 90.00](-0.09)
[90.00, _](-0.10)
default (
	spend
	[0.00, 0.10](+0.05)
	[0.10, 0.20](+0.04)
	[0.20, 0.30](+0.03)
	[0.30, 0.40](+0.02)
	[0.40, 0.60](+0.01)
	[0.60, 2.00](+0.00)
	[2.00, 3.00](-0.01)
	[3.00, 5.00](-0.02)
	[5.00, 8.00](-0.03)
	[8.00, 12.00](-0.04)
	[12.00, 16.00](-0.05)
	[16.00, 22.00](-0.06)
	[22.00, 30.00](-0.07)
	[30.00, 40.00](-0.08)
	[40.00, 50.00](-0.09)
	[50.00, _](-0.10)
	default (+0.05)
)
`

func main() {
	program := bidscript.Program{Source: programScript}

	metrics := bidscript.Metrics{
		Impressions: 0,
		Clicks:      0,
		Orders:      0,
		Spend:       0.0,
		Sales:       0.0,
		CTR:         0.0,
		CPC:         0.0,
		ACoS:        0.21,
		RoaS:        0.0,
	}
	res, err := bidscript.Run(context.Background(), program, &metrics)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println(res.String())
}
