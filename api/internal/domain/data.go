package domain

import (
	"database/sql/driver"
	"fmt"
	"time"
)

const formatoData = "2006-01-02"

// Data é uma data sem hora (nascimento, vacina), lida e escrita como "2024-03-01".
// A data "zero" significa "não informada" e vira null no JSON e no banco.
type Data struct {
	time.Time
}

func NovaData(ano int, mes time.Month, dia int) Data {
	return Data{time.Date(ano, mes, dia, 0, 0, 0, 0, time.UTC)}
}

func (d Data) Informada() bool { return !d.IsZero() }

func (d Data) MarshalJSON() ([]byte, error) {
	if !d.Informada() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Format(formatoData) + `"`), nil
}

func (d *Data) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" || s == `""` {
		d.Time = time.Time{}
		return nil
	}
	t, err := time.Parse(`"`+formatoData+`"`, s)
	if err != nil {
		return fmt.Errorf("data inválida %s: use o formato AAAA-MM-DD", s)
	}
	d.Time = t
	return nil
}

// Scan e Value ensinam o database/sql a ler e gravar o tipo Data.
func (d *Data) Scan(v any) error {
	switch t := v.(type) {
	case nil:
		d.Time = time.Time{}
	case time.Time:
		d.Time = t
	default:
		return fmt.Errorf("não sei ler %T como Data", v)
	}
	return nil
}

func (d Data) Value() (driver.Value, error) {
	if !d.Informada() {
		return nil, nil
	}
	return d.Time, nil
}
