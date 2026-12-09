package faturas_test

import (
	"strings"
	"testing"

	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/faturas"
)

const header = "bank,date,value,description,card,installments,type\n"

func TestReadCSV(t *testing.T) {
	lines, err := faturas.ReadCSV(strings.NewReader(header +
		"nubank,2026-10-05,50.10,\"Market, downtown\",9420,,compra\n" +
		"nubank,2026-09-12,236.84,Latam Dcp,9420,2/3,compra\n" +
		"nubank,2026-10-31,1.23,IOF,,,encargo\n" +
		"nubank,2026-10-20,19.90,Uber,9420,,estorno\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 4 {
		t.Fatalf("got %d lines", len(lines))
	}
	if l := lines[0]; l.Description != "Market, downtown" || l.Amount != vo.NewMoney(5010) || l.CardDigits != "9420" || l.Kind != vo.Purchase {
		t.Errorf("line 0 = %+v", l)
	}
	if in := lines[1].Installment; in == nil || in.Number != 2 || in.Total != 3 {
		t.Errorf("line 1 installment = %+v", in)
	}
	if lines[2].Kind != vo.Fee || lines[2].CardDigits != "" || lines[3].Kind != vo.Refund {
		t.Errorf("kinds = %s, %s", lines[2].Kind, lines[3].Kind)
	}
}

func TestReadCSVErrors(t *testing.T) {
	for name, csv := range map[string]string{
		"empty":           "",
		"wrong header":    "bank,date,value\n",
		"unknown type":    header + "nubank,2026-10-05,1.00,X,,,pagamento\n",
		"bad amount":      header + "nubank,2026-10-05,1,00,X,,,compra\n",
		"bad installment": header + "nubank,2026-10-05,1.00,X,,a/b,compra\n",
		"bad date":        header + "nubank,05/10/2026,1.00,X,,,compra\n",
	} {
		if _, err := faturas.ReadCSV(strings.NewReader(csv)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if lines, err := faturas.ReadCSV(strings.NewReader(header)); err != nil || len(lines) != 0 {
		t.Errorf("header only = %v, %v", lines, err)
	}
}
