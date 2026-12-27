package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx   context.Context
	cache *lru.Cache[string, []byte]
}

func NewApp() *App {
	cache, err := lru.New[string, []byte](512)
	if err != nil {
		log.Fatalf("failed to create cache: %v", err)
	}
	return &App{cache: cache}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) SaveUserConfig(u UserConfig) string {
	isValid, errorMessage := u.Validate()
	if !isValid {
		ShowWarningDialog(a.ctx, "Грешна конфигурация", errorMessage)
		return ""
	}

	c, err := LoadConfig(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	c.User = u
	err = SaveConfig(a, c)
	if err != nil {
		ShowErrorDialog(a.ctx, "Грешка при запазване на файла", err.Error())
		return ""
	}

	return "Успешно запазено"
}

func (a *App) SaveSettingsConfig(s Settings) string {
	c, err := LoadConfig(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	c.Settings = s
	err = SaveConfig(a, c)
	if err != nil {
		ShowErrorDialog(a.ctx, "Грешка при запазване на файла", err.Error())
		return ""
	}

	return "Успешно запазено"
}

func (a *App) SaveTaxesConfig(t TaxesConfig) string {
	isValid, errorMessage := t.Validate()
	if !isValid {
		ShowWarningDialog(a.ctx, "Грешна конфигурация", errorMessage)
		return ""
	}

	c, err := LoadConfig(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	c.TaxesConfig = t
	err = SaveConfig(a, c)
	if err != nil {
		ShowErrorDialog(a.ctx, "Грешка при запазване на файла", err.Error())
		return ""
	}

	return "Успешно запазено"
}

func (a *App) LoadUserConfig() UserConfig {
	c, err := LoadConfig(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return UserConfig{}
	}
	return c.User
}

func (a *App) LoadSettingsConfig() Settings {
	c, err := LoadConfig(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return Settings{}
	}
	return c.Settings
}

func (a *App) LoadTaxesConfig() TaxesConfig {
	c, err := LoadConfig(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return TaxesConfig{}
	}
	return c.TaxesConfig
}

func (a *App) LoadTaxesConfigLabels() []string {
	return GetLabelsForTaxesConfig()
}

func (a *App) LoadAllIncomeData() []IncomeForm {
	rows, err := GetIncomeData(a)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return []IncomeForm{}
	}
	return rows
}

func (a *App) LoadIncomeDataForMonth(month int, year int) IncomeForm {
	row, err := GetDataFromFileForMonth(a, month, year)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return IncomeForm{}
	}
	return row
}

func (a *App) LoadWorkDaysForMonth(f IncomeForm) WorkDaysParts {
	daysTotal := GetWorkDaysNumber(f.Year, f.Month)
	daysActual := daysTotal

	if f.DayStart > 0 || f.DayEnd > 0 {
		daysActual = subtractWorkDays(daysActual, f)
	}

	return WorkDaysParts{TotalInMonth: int(daysTotal), Actual: int(daysActual)}
}

func (a *App) LoadAlerts() string {
	personalData := a.LoadUserConfig()
	if !personalData.isPopulated() {
		return "Попълнете личните си данни за да генерирате декларации. Проверете \"Общо заболяване и майчинство\" в Настройките."
	}
	return ""
}

func (a *App) SaveIncomeForm(f IncomeForm) string {
	existingForm, err := GetDataFromFileForMonth(a, int(f.Month), int(f.Year))
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return err.Error()
	}

	if existingForm.Month > 0 {
		ShowWarningDialog(a.ctx, "", fmt.Sprintf("Данните за %d/%d вече съществуват, изтрийте ги, за да въведете нови", f.Month, f.Year))
		return ""
	}

	f.TaxesConfig = a.LoadTaxesConfig()
	f.Settings = a.LoadSettingsConfig()

	isValid, errorMessage := f.Validate()
	if !isValid {
		ShowWarningDialog(a.ctx, "", errorMessage)
		return ""
	}

	// For the skipped month the Declaration 1 is not required, so we don't need to check the number of workdays
	if !f.IsMonthSkipped {
		// The number of workdays might change, we don't want to forbid entering the data altogether,
		// just show the warning message that according to the program, the number is incorrect
		areWorkDaysValid, errorMsg := ValidateWorkDays(f)
		if !areWorkDaysValid {
			answer := ShowQuestionDialog(a.ctx, "", errorMsg+" Сигурни ли сте, че искате да продължите?", "")
			if answer == "No" {
				return ""
			}
		}
	}

	// If this is not the 1st month and there were other months added for this year,
	// check that we don't have a gap
	if f.Month > 1 {
		previousMonthThisYear, err := GetDataFromFileForPreviousMonth(a, f.Month, f.Year)
		if err != nil {
			ShowErrorDialog(a.ctx, "", err.Error())
			return err.Error()
		}

		if previousMonthThisYear != 0 && previousMonthThisYear != f.Month-1 {
			errorMessagePreviousMonth := fmt.Sprintf(
				"Моля, първо въведете данни за останалите месеци след %d/%d. Ако нямате дейност, отбележете \"Не съм упражнявал дейност\". Това е необходимо за правилното изчисляване.",
				previousMonthThisYear,
				f.Year,
			)
			ShowWarningDialog(a.ctx, "", errorMessagePreviousMonth)
			return ""
		}
	}

	// Calculate approximate taxes and social security, save them together with the form
	CalculateSocialSecurityAndTaxForMonth(&f)

	err = AddDataToFile(a, f)
	if err != nil {
		return err.Error()
	}

	res := "Успешно запазено."
	if f.IsMonthSkipped {
		res += " Декларация 1 не се подава."
	}

	return res
}

func (a *App) UpdateForm(f IncomeForm) string {
	existingForm, err := GetDataFromFileForMonth(a, int(f.Month), int(f.Year))
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	if existingForm.Month > 0 {
		// Allow updating only some values
		existingForm.TaxesReallyPaidCents = f.TaxesReallyPaidCents
		existingForm.SocialSecurityReallyPaidParts = f.SocialSecurityReallyPaidParts
		existingForm.SocialSecurityReallyPaidCents = f.SocialSecurityReallyPaidParts.PensionPartOneCents + f.SocialSecurityReallyPaidParts.PensionPartTwoCents + f.SocialSecurityReallyPaidParts.HealthInsuranceCents
	} else {
		ShowErrorDialog(a.ctx, "", fmt.Sprintf("Данните за месец %d не са намерени", f.Month))
		return ""
	}

	// Remove previous record and save the new one
	err = DeleteDataFromFile(a, int(f.Month), int(f.Year))
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	err = AddDataToFile(a, existingForm)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	return "Успешно запазено"
}

func (a *App) ConfirmPaidSocialSecurity(month int, year int) bool {
	f, err := GetDataFromFileForMonth(a, month, year)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return false
	}

	toPay := float64(f.SocialSecurityToPayCents) / float64(MoneyDivider)

	question := fmt.Sprintf(
		"Осигуровките в размер на %s EUR за %d/%d са платени.",
		fmt.Sprintf("%.2f", toPay),
		month,
		year,
	)
	answer := ShowQuestionDialog(a.ctx, "Потвърдете действието", question, "")
	if answer == "No" {
		return false
	}

	// The user confirmed that he paid the calculated sum
	f.SocialSecurityReallyPaidCents = f.SocialSecurityToPayCents
	f.SocialSecurityReallyPaidParts = SocialSecurityParts{
		PensionPartOneCents:  f.SocialSecurityToPayParts.PensionPartOneCents,
		PensionPartTwoCents:  f.SocialSecurityToPayParts.PensionPartTwoCents,
		HealthInsuranceCents: f.SocialSecurityToPayParts.HealthInsuranceCents,
	}

	a.UpdateForm(f)

	return true
}

func (a *App) DeleteData(month int, year int) string {
	question := fmt.Sprintf(
		"Сигурни ли сте, че искате да изтриете данните за %d/%d? Изтритите данни не се възстановяват!",
		month,
		year,
	)
	answer := ShowQuestionDialog(a.ctx, "Потвърдете действието", question, "")

	if answer == "No" {
		return ""
	}

	err := DeleteDataFromFile(a, month, year)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}
	return "Успешно изтрито"
}

func (a *App) GetActiveMonthsNumber(year int) int {
	rows, err := GetDataFromFileForYear(a, year)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return 0
	}
	activeMonths := 0
	for _, f := range rows {
		if f.IsMonthSkipped == false {
			activeMonths++
		}
	}
	return activeMonths
}

func (a *App) DoYearlyAlignment(year int) YearlyAlignmentResult {
	rows, err := GetDataFromFileForYear(a, year)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return YearlyAlignmentResult{}
	}

	result := GetYearlyAlignmentResult(rows)
	if !result.IsCalculated {
		ShowWarningDialog(a.ctx, "", "Няма данни за тази година")
		return YearlyAlignmentResult{}
	}
	return result
}

func (a *App) GenerateDeclarationOne(month int, year int, isCorrection bool, isObliteration bool) string {
	var res string

	if isObliteration && isCorrection {
		ShowErrorDialog(a.ctx, "", "Изберете корекция ИЛИ заличаване")
		return ""
	}

	incomeForm, errForm := GetDataFromFileForMonth(a, month, year)
	if errForm != nil {
		return errForm.Error()
	}

	personalData := a.LoadUserConfig()
	settings := a.LoadSettingsConfig()

	if !personalData.isPopulated() {
		ShowWarningDialog(a.ctx, "", "Попълнете личните си данни за да генерирате декларацията")
		return ""
	}

	var content []byte
	var err error

	if isObliteration {
		content, err = MakeDeclarationOneObliteration(incomeForm, personalData)
	} else {
		content, err = MakeDeclarationOne(incomeForm, personalData, settings, isCorrection)
	}

	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	var postfix string
	if isCorrection {
		postfix = "_correction"
	}
	if isObliteration {
		postfix = "_obliteration"
	}

	res, err = a.SaveDeclarationToFile(content, fmt.Sprintf("Declaration_1_%d_%02d%s", year, month, postfix))
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}
	// Dialog cancelled
	if res == "" {
		return res
	}

	res += "\nСлед плащането в НАП попълнете платени осигуровки в Въведени данни за Декларацията 6"

	return res
}

func (a *App) PreviewDeclarationSix(year int) DeclarationSixData {
	d := DeclarationSixData{SocialSecurityParts{}, SocialSecurityParts{}, map[int16]SocialSecurityParts{}}

	rows, err := GetDataFromFileForYear(a, year)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return d
	}

	personalData := a.LoadUserConfig()
	if !personalData.isPopulated() {
		ShowWarningDialog(a.ctx, "", "Попълнете личните си данни за да генерирате декларацията")
		return d
	}

	if len(rows) == 0 {
		ShowWarningDialog(a.ctx, "", "Няма въведени данни")
		return d
	}

	sums := SocialSecurityParts{}

	for _, f := range rows {
		if f.IsMonthSkipped {
			continue
		}

		paidSums := f.SocialSecurityReallyPaidParts
		sums.PensionPartOneCents += paidSums.PensionPartOneCents   // ДОО
		sums.PensionPartTwoCents += paidSums.PensionPartTwoCents   // ДЗПО
		sums.HealthInsuranceCents += paidSums.HealthInsuranceCents // НЗОК

		d.ByMonth[f.Month] = paidSums
	}

	d.SocialSecurityParts = sums

	if sums.PensionPartOneCents == 0 {
		ShowWarningDialog(a.ctx, "", "Няма данни за платени осигуровки")
		return d
	}

	d.Aligned = GetAlignedSocialSecurityForDeclarationSix(rows, a.LoadSettingsConfig())

	return d
}

func (a *App) GenerateDeclarationSix(year int, sums SocialSecurityParts, isCorrectionDecl6 bool) string {
	var res string

	personalData := a.LoadUserConfig()
	if !personalData.isPopulated() {
		ShowWarningDialog(a.ctx, "", "Попълнете личните си данни за да генерирате декларацията")
		return ""
	}

	if year < MinYear {
		ShowErrorDialog(a.ctx, "", "Невалидна година")
		return ""
	}

	content, err := MakeDeclarationSix(year, personalData, sums, isCorrectionDecl6)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	postfix := ""
	if isCorrectionDecl6 {
		postfix = "_correction"
	}

	res, err = a.SaveDeclarationToFile(content, fmt.Sprintf("Declaration_6_%d%s", year, postfix))
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}
	// Dialog cancelled
	if res == "" {
		return res
	}

	return res
}

func (a *App) SaveDeclarationToFile(content []byte, filename string) (string, error) {
	var err error
	var options runtime.SaveDialogOptions

	options.DefaultFilename = fmt.Sprintf("%s.txt", filename)
	options.DefaultDirectory, err = os.UserHomeDir()
	if err != nil {
		return "", err
	}
	saveFilePath, err := runtime.SaveFileDialog(a.ctx, options)
	if err != nil {
		return "", err
	}
	if saveFilePath == "" {
		// Can happen when user cancels the dialog
		return "", nil
	}

	err = SaveToFile(saveFilePath, content)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Успешно, файлът беше записан в %s", saveFilePath), nil
}

func (a *App) CalculateTaxForQuarter(quarter int, year int) CalculatedTax {
	result := CalculatedTax{
		TotalIncomeCents: 0,
		TaxCents:         0,
		Quarter:          quarter,
		Year:             year,
	}

	if quarter > 4 || quarter < 1 {
		ShowErrorDialog(a.ctx, "", "Невалидно тримесечие")
		return result
	}

	if year < MinYear {
		ShowErrorDialog(a.ctx, "", "Невалидна година")
		return result
	}

	rows, err := GetDataFromFileForQuarter(a, quarter, year, &result)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return result
	}

	if len(rows) == 0 {
		ShowWarningDialog(a.ctx, "", "Няма данни за това тримесечие")
		return result
	}

	result.TotalIncomeCents, err = CalculateIncomeForThreeMonths(rows)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return result
	}

	err = CalculateAdvanceTaxForThreeMonths(rows, &result)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return result
	}

	result.IsCalculated = true
	result.TaxesConfig = rows[0].TaxesConfig
	return result
}

func (a *App) SavePaidTaxForQuarter(quarter int, year int, amountCents int64) string {
	// Find the last month in the quarter and save the paid tax there
	lastMonth := (quarter-1)*3 + 3
	row, err := GetDataFromFileForMonth(a, lastMonth, year)
	if err != nil {
		ShowWarningDialog(a.ctx, "", err.Error())
		return ""
	}
	if row.Month != int16(lastMonth) {
		ShowWarningDialog(a.ctx, "", "Въведете данните за трите месеца, за да запазите платения данък за тримесечието. Ако сте прекъснали дейност, въведете нулев доход и нулев осигурителен доход.")
		return ""
	}

	if row.TaxesReallyPaidCents > 0 {
		answer := ShowQuestionDialog(
			a.ctx,
			"Потвърдете действието",
			"Вече имате въведен платен данък за това тримесечие! Да презапиша ли стойността?",
			"",
		)

		if answer == "No" {
			return ""
		}
	}

	row.TaxesReallyPaidCents = amountCents
	return a.UpdateForm(row)
}

func (a *App) ExportData() string {
	var err error
	var options runtime.SaveDialogOptions

	currentTime := time.Now().Local()
	options.DefaultFilename = fmt.Sprintf("Bumashtina_%s.zip", currentTime.Format("2006-01-02"))
	options.DefaultDirectory, err = os.UserHomeDir()
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}
	saveFilePath, err := runtime.SaveFileDialog(a.ctx, options)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}
	if saveFilePath == "" {
		// Can happen when user cancels the dialog

		return ""
	}

	// Zip both files into one archive
	err = exportIntoZip(saveFilePath)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	return fmt.Sprintf("Успешно, файлът беше записан в %s", saveFilePath)
}

func (a *App) ImportData() string {
	var err error
	var options runtime.OpenDialogOptions
	options.DefaultDirectory, err = os.UserHomeDir()
	options.Filters = []runtime.FileFilter{{Pattern: "*.zip"}}
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}
	openFilePath, err := runtime.OpenFileDialog(a.ctx, options)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	if openFilePath == "" {
		return ""
	}

	if filepath.Ext(openFilePath) != ".zip" {
		ShowErrorDialog(a.ctx, "", "Избраният файл не е .zip")
		return ""
	}

	answer := ShowQuestionDialog(
		a.ctx,
		"Потвърдете действието",
		"Потвърждавате ли импорт на данните? Съществуващите настройки и данни ще бъдат заличени!",
		"",
	)

	if answer == "No" {
		return ""
	}

	err = importFromZip(a.cache, openFilePath)
	if err != nil {
		ShowErrorDialog(a.ctx, "", err.Error())
		return ""
	}

	return "Данните са импортирани успешно"
}
