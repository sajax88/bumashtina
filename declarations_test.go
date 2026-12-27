package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestMakeDeclarationOne(t *testing.T) {
	tests := []struct {
		name         string
		form         IncomeForm
		user         UserConfig
		settings     Settings
		isCorrection bool
		wantErr      bool
		errMsg       string
		expected     []byte
	}{
		{
			name: "Valid Input",
			form: IncomeForm{
				Month:             7,
				Year:              2026,
				TaxedIncomeCents:  206320,
				DayStart:          0,
				DayEnd:            0,
				WorkDaysTotal:     22,
				WorkDaysSickLeave: 2,
				TaxesConfig:       GetDefaultTaxesConfig(),
			},
			user: UserConfig{
				FirstName:  "Иван",
				MiddleName: "Петров",
				LastName:   "Иванов",
				Egn:        "1234567890",
				Bulstat:    "987654321",
			},
			settings: Settings{
				IsPregnancyInsuranceEnabled: false,
			},
			isCorrection: false,
			wantErr:      false,
			expected:     readFileOrPanic("testdata/declaration_one_valid.txt"),
		},
		{
			name: "Valid with Correction",
			form: IncomeForm{
				Month:             7,
				Year:              2026,
				TaxedIncomeCents:  206320,
				DayStart:          0,
				DayEnd:            0,
				WorkDaysTotal:     22,
				WorkDaysSickLeave: 2,
				TaxesConfig:       GetDefaultTaxesConfig(),
			},
			user: UserConfig{
				FirstName:  "Иван",
				MiddleName: "Петров",
				LastName:   "Иванов",
				Egn:        "1234567890",
				Bulstat:    "987654321",
			},
			settings: Settings{
				IsPregnancyInsuranceEnabled: false,
			},
			isCorrection: true,
			wantErr:      false,
			expected:     readFileOrPanic("testdata/declaration_one_correction_valid.txt"),
		},
		{
			name: "Negative Work Days Real",
			form: IncomeForm{
				Month:             7,
				Year:              2026,
				DayStart:          1,
				DayEnd:            31,
				WorkDaysTotal:     10,
				WorkDaysSickLeave: 15,
			},
			user:         UserConfig{},
			settings:     Settings{},
			isCorrection: false,
			wantErr:      true,
			errMsg:       "Невалидна стойност на работни дни: -5",
		},
		{
			name: "Work Days Real Over Max Limit",
			form: IncomeForm{
				Month:             7,
				Year:              2026,
				DayStart:          1,
				DayEnd:            31,
				WorkDaysTotal:     40,
				WorkDaysSickLeave: 5,
			},
			user:         UserConfig{},
			settings:     Settings{},
			isCorrection: false,
			wantErr:      true,
			errMsg:       "Невалидна стойност на работни дни: 35",
		},
		{
			name: "Zero Taxed Income",
			form: IncomeForm{
				Month:             7,
				Year:              2026,
				TaxedIncomeCents:  0,
				DayStart:          1,
				DayEnd:            31,
				WorkDaysTotal:     22,
				WorkDaysSickLeave: 0,
				TaxesConfig: TaxesConfig{
					PensionPercentagePartOne:     5.0,
					PensionPercentagePartTwo:     2.5,
					PregnancyInsurancePercentage: 3.0,
					HealthInsurancePercentage:    8.0,
				},
			},
			user: UserConfig{},
			settings: Settings{
				IsPregnancyInsuranceEnabled: true,
			},
			isCorrection: false,
			wantErr:      true,
			errMsg:       "Нулев осигурителен доход, декларацията не се подава",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MakeDeclarationOne(tt.form, tt.user, tt.settings, tt.isCorrection)

			if (err != nil) != tt.wantErr {
				t.Errorf("MakeDeclarationOne() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("MakeDeclarationOne() error = %v, expected error message = %v", err.Error(), tt.errMsg)
			}

			// It's important to keep Windows line endings in the test data - that's how NRA expects them!
			// If you see the diff in \r symbol, re-check if the test declaration file was not accidentally commited just with LF ending
			if !tt.wantErr && !bytes.Equal(result, tt.expected) {
				t.Errorf(
					"MakeDeclarationOne() result is not equal to expected. Diff from expected: %v",
					cmp.Diff(tt.expected, result),
				)
			}
		})
	}
}

func TestMakeDeclarationOneObliteration(t *testing.T) {
	tests := []struct {
		name     string
		form     IncomeForm
		user     UserConfig
		wantErr  bool
		errMsg   string
		expected []byte
	}{
		{
			name: "Valid Input",
			form: IncomeForm{
				Month:             7,
				Year:              2026,
				TaxedIncomeCents:  206320,
				DayStart:          0,
				DayEnd:            0,
				WorkDaysTotal:     22,
				WorkDaysSickLeave: 2,
				TaxesConfig:       GetDefaultTaxesConfig(),
			},
			user: UserConfig{
				FirstName:  "Иван",
				MiddleName: "Петров",
				LastName:   "Иванов",
				Egn:        "1234567890",
				Bulstat:    "987654321",
			},
			wantErr:  false,
			expected: readFileOrPanic("testdata/declaration_one_obliteration_valid.txt"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MakeDeclarationOneObliteration(tt.form, tt.user)

			if (err != nil) != tt.wantErr {
				t.Errorf("MakeDeclarationOneObliteration() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("MakeDeclarationOneObliteration() error = %v, expected error message = %v", err.Error(), tt.errMsg)
			}

			// It's important to keep Windows line endings in the test data - that's how NRA expects them!
			// If you see the diff in \r symbol, re-check if the test declaration file was not accidentally commited just with LF ending
			if !tt.wantErr && !bytes.Equal(result, tt.expected) {
				t.Errorf(
					"MakeDeclarationOneObliteration() result is not equal to expected. Diff from expected: %v",
					cmp.Diff(tt.expected, result),
				)
			}
		})
	}
}

func TestMakeDeclarationSix(t *testing.T) {
	tests := []struct {
		name                string
		year                int
		user                UserConfig
		socialSecurityParts SocialSecurityParts
		wantErr             bool
		errMsg              string
		expected            []byte
		isCorrectionDecl6   bool
	}{
		{
			name: "Valid Input",
			year: 2026,
			user: UserConfig{
				FirstName:  "Иван",
				MiddleName: "Петров",
				LastName:   "Иванов",
				Egn:        "1234567890",
				Phone:      "0876123456",
				Email:      "ivanov@gmail.com",
			},
			socialSecurityParts: SocialSecurityParts{
				PensionPartOneCents:  156260,
				PensionPartTwoCents:  52790,
				HealthInsuranceCents: 84465,
			},
			wantErr:           false,
			expected:          readFileOrPanic("testdata/declaration_six_valid.txt"),
			isCorrectionDecl6: false,
		},
		{
			name: "Correction",
			year: 2026,
			user: UserConfig{
				FirstName:  "Иван",
				MiddleName: "Петров",
				LastName:   "Иванов",
				Egn:        "1234567890",
				Phone:      "0876123456",
				Email:      "ivanov@gmail.com",
			},
			socialSecurityParts: SocialSecurityParts{
				PensionPartOneCents:  156260,
				PensionPartTwoCents:  52790,
				HealthInsuranceCents: 84465,
			},
			wantErr:           false,
			expected:          readFileOrPanic("testdata/declaration_six_correction.txt"),
			isCorrectionDecl6: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MakeDeclarationSix(tt.year, tt.user, tt.socialSecurityParts, tt.isCorrectionDecl6)

			if (err != nil) != tt.wantErr {
				t.Errorf("MakeDeclarationSix() returned unexpected error %v", err)
				return
			}

			// It's important to keep Windows line endings in the test data - that's how NRA expects them!
			// If you see the diff in \r symbol, re-check if the test declaration file was not accidentally commited just with LF ending
			if !tt.wantErr && !bytes.Equal(result, tt.expected) {
				t.Errorf(
					"MakeDeclarationSix() result is not equal to expected. Diff from expected: %v",
					cmp.Diff(tt.expected, result),
				)
			}
		})
	}
}

func readFileOrPanic(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return data
}
