package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

func MakeDeclarationOne(f IncomeForm, u UserConfig, s Settings, isCorrection bool) ([]byte, error) {
	f.WorkDaysReal = f.WorkDaysTotal - f.WorkDaysSickLeave
	if f.WorkDaysReal < 0 || f.WorkDaysReal > 31 {
		return nil, errors.New(fmt.Sprintf("Невалидна стойност на работни дни: %d", f.WorkDaysReal))
	}

	if f.TaxedIncomeCents == 0 {
		return nil, errors.New("Нулев осигурителен доход, декларацията не се подава")
	}

	initials := strings.ToUpper(firstSymbol(u.FirstName) + firstSymbol(u.MiddleName))

	pensionPercentage := f.TaxesConfig.PensionPercentagePartOne
	if s.IsPregnancyInsuranceEnabled {
		pensionPercentage += f.TaxesConfig.PregnancyInsurancePercentage
	}

	taxedIncome := float32(f.TaxedIncomeCents) / float32(MoneyDivider)

	correctionCode := "0"
	if isCorrection {
		correctionCode = "1"
	}

	fields := []string{
		fmt.Sprintf("%d", f.Month),
		fmt.Sprintf("%d", f.Year),
		u.Bulstat,
		u.Egn,
		"0",
		strings.ToUpper(u.LastName),
		initials,
		"12", // Самоосигуряващо се лице
		fmt.Sprintf("%02d", f.DayStart),
		fmt.Sprintf("%02d", f.DayEnd),
		"00",
		"00",
		"00",
		"00",
		"00",
		"00",
		"00",
		"00",
		fmt.Sprintf("%02d00", f.WorkDaysTotal),
		fmt.Sprintf("%02d", f.WorkDaysReal),
		fmt.Sprintf("%02d", f.WorkDaysSickLeave),
		"00",
		"00",
		"00",
		"00",
		"000",
		"000",
		"0",
		"",
		"0",
		"0000",
		"0.00",
		"0.00",
		fmt.Sprintf("%.2f", taxedIncome),
		"0.00",
		fmt.Sprintf("%.2f", pensionPercentage),
		"0.00",
		fmt.Sprintf("%.2f", f.TaxesConfig.HealthInsurancePercentage),
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		fmt.Sprintf("%.2f", f.TaxesConfig.PensionPercentagePartTwo),
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0",
		correctionCode, // Код корекция: 1 - коригиране, 8 - заличаване
		"NRAD12008",
	}

	return buildDeclarationOneFile(fields)
}

func MakeDeclarationOneObliteration(f IncomeForm, u UserConfig) ([]byte, error) {
	initials := strings.ToUpper(firstSymbol(u.FirstName) + firstSymbol(u.MiddleName))

	// При заличаване се попълват т. 1, 2, 3, 4, 5, 5.1, 6, 7 и 12 от декларацията.
	fields := []string{
		fmt.Sprintf("%d", f.Month),
		fmt.Sprintf("%d", f.Year),
		u.Bulstat,
		u.Egn,
		"0",
		strings.ToUpper(u.LastName),
		initials,
		"12", // Самоосигуряващо се лице
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"0",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0.00",
		"0",
		"8", // Код корекция: 1 - коригиране, 8 - заличаване
		"NRAD12008",
	}
	return buildDeclarationOneFile(fields)
}

func buildDeclarationOneFile(fields []string) ([]byte, error) {
	endSymbol := ""

	withQuotes := []int{2, 3, 5, 6, 18, 28, 30}
	result := joinFields(fields, ",", withQuotes) + "\r\n" + endSymbol

	result, err := toWindows1251(result)
	if err != nil {
		return nil, err
	}

	return []byte(result), nil
}

func MakeDeclarationSix(year int, u UserConfig, sums SocialSecurityParts, isCorrectionDecl6 bool) ([]byte, error) {
	endSymbol := ""
	fullName := strings.ToUpper(u.FirstName + " " + u.MiddleName + " " + u.LastName)

	correctionCode := "0"
	if isCorrectionDecl6 {
		correctionCode = "1"
	}

	fields := []string{
		u.Egn,
		fullName,
		"0",
		strings.ToUpper(u.Email),
		u.Phone,
		u.Phone,
		"13",
		fmt.Sprintf("%d", year),
		"",
		correctionCode, // Код корекция: 1 - коригиране
		"",
		fmt.Sprintf("%.2f", float64(sums.PensionPartOneCents)/float64(MoneyDivider)),
		"",
		fmt.Sprintf("%.2f", float64(sums.PensionPartTwoCents)/float64(MoneyDivider)),
		"",
		fmt.Sprintf("%.2f", float64(sums.HealthInsuranceCents)/float64(MoneyDivider)),
	}
	fields = append(fields, make([]string, 42)...)
	fields = append(fields, "NRAD62007")

	withQuotes := []int{0, 1, 3, 4, 5}
	result := joinFields(fields, ",", withQuotes) + "\r\n" + endSymbol

	result, err := toWindows1251(result)
	if err != nil {
		return nil, err
	}

	return []byte(result), nil
}

func joinFields(fields []string, separator string, withQuotes []int) string {
	result := ""
	for i, field := range fields {
		// The last field should always be quoted
		if slices.Contains(withQuotes, i) || i == len(fields)-1 {
			field = `"` + field + `"`
		}
		result += field
		if i < len(fields)-1 {
			result += separator
		}
	}
	return result
}

func toWindows1251(utf8String string) (string, error) {
	reader := transform.NewReader(bytes.NewBufferString(utf8String), charmap.Windows1251.NewEncoder())
	encodedBytes, err := io.ReadAll(reader)
	return string(encodedBytes), err
}

func firstSymbol(s string) string {
	r := []rune(s)
	if len(r) >= 1 {
		return string(r[:1])
	}
	return s
}
