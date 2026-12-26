<script lang="ts">
    import {ArrowBigDown, ArrowBigUp, BookText, CircleCheck, Info as InfoIcon, Save} from 'lucide-svelte';
    import {GenerateDeclarationOne, LoadTaxesConfig, SaveIncomeForm, LoadWorkDaysForMonth} from "../../wailsjs/go/main/App.js";
    import {BrowserOpenURL} from "../../wailsjs/runtime";
    import {onMount} from 'svelte';

    import Info from "../components/Info.svelte"
    import AlertsBanner from "../components/AlertsBanner.svelte";
    import DeclarationSix from "../components/DeclarationSix.svelte";
    import Taxes from "../components/Taxes.svelte";
    import {main} from "../../wailsjs/go/models";
    import IncomeForm = main.IncomeForm;
    import {fade} from 'svelte/transition';
    import {MONEY_DIVIDER} from "../constants";

    let form = {
        Month: String(new Date().getMonth()), // We want a previous month
        Year: new Date().getFullYear(),
        MonthIncome: "",
        TaxedIncome: "",
        DayStart: 0,
        DayEnd: 0,
        WorkDaysTotal: 0,
        WorkDaysSickLeave: 0,
        IsMonthSkipped: false,
    }

    let workDaysInMonth = 0;

    let configTaxes;
    let declarationResult;
    let showSkippedMonthInfo = false;
    let showInsuranceIncomeInfo = false;
    let isCorrectionDecl1 = false;
    let isObliterationDecl1 = false;
    let recalculateTaxedIncome = true;

    onMount(async () => {
        await load_configs()
    });

    async function load_configs(): Promise<void> {
        const [taxes, workDaysParts] = await Promise.all([
            LoadTaxesConfig(),
            LoadWorkDaysForMonth(buildFormPayload()),
        ]);

        configTaxes = taxes;

        form.WorkDaysTotal = workDaysParts.Actual
        workDaysInMonth = workDaysParts.TotalInMonth
    }

    function setMinIncome(): void {
        if (form.IsMonthSkipped) {
            return;
        }
        form.TaxedIncome = String(configTaxes.MinInsuranceIncomeCents / MONEY_DIVIDER);
    }

    function setMaxIncome(): void {
        if (form.IsMonthSkipped) {
            return;
        }
        form.TaxedIncome = String(configTaxes.MaxInsuranceIncomeCents / MONEY_DIVIDER);
    }

    async function recalculateWorkDays() {
        const workDaysParts = await LoadWorkDaysForMonth(buildFormPayload())

        form.WorkDaysTotal = workDaysParts.Actual;
        workDaysInMonth = workDaysParts.TotalInMonth;

        if (recalculateTaxedIncome && (form.DayStart || form.DayEnd)) {
            onGrossIncomeChange();
        }
    }

    $: onIsMonthSkippedChange(form.IsMonthSkipped);
    function onIsMonthSkippedChange(isSkipped: boolean) {
        if (isSkipped) {
            form.MonthIncome = "";
            form.TaxedIncome = "";
        }
    }

    const onGrossIncomeChange = () => {
        if (
            form.MonthIncome !== ""
            && parseFloat(form.MonthIncome) > 0
        ) {
            let monthIncomeFloat = parseFloat(form.MonthIncome);
            let taxedIncomeFloat = monthIncomeFloat - monthIncomeFloat * configTaxes.ExpensesPercentage / 100

            if (taxedIncomeFloat < configTaxes.MinInsuranceIncomeCents / MONEY_DIVIDER) {
                taxedIncomeFloat = configTaxes.MinInsuranceIncomeCents / MONEY_DIVIDER;
            }

            if (taxedIncomeFloat > configTaxes.MaxInsuranceIncomeCents / MONEY_DIVIDER) {
                taxedIncomeFloat = configTaxes.MaxInsuranceIncomeCents / MONEY_DIVIDER;
            }

            taxedIncomeFloat = recalculateTaxedIncomeProportionally(taxedIncomeFloat)

            form.TaxedIncome = String(Math.round(taxedIncomeFloat * 100) / 100);
        }
    }

    function saveIncome(): void {
        let formToSave = buildFormPayload()

        SaveIncomeForm(formToSave).then((result) => {
            declarationResult = result;
            setTimeout(() => {
                declarationResult = ""
            }, 30000)
        });
    }

    function generateDeclarationOne(): void {
        GenerateDeclarationOne(parseInt(form.Month), form.Year, isCorrectionDecl1, isObliterationDecl1);
    }

    function buildFormPayload(): IncomeForm {
        return new IncomeForm({
            Month: parseInt(form.Month),
            Year: form.Year,
            MonthIncomeCents: Math.round(parseFloat(form.MonthIncome) * MONEY_DIVIDER),
            TaxedIncomeCents: Math.round(parseFloat(form.TaxedIncome) * MONEY_DIVIDER),
            DayStart: form.DayStart,
            DayEnd: form.DayEnd,
            WorkDaysTotal: form.WorkDaysTotal,
            WorkDaysSickLeave: form.WorkDaysSickLeave,
            IsMonthSkipped: form.IsMonthSkipped,
        })
    }

    // In case we start or stop working this month, taxed income should be recalculated proportionally to the actual work days
    function recalculateTaxedIncomeProportionally(taxedIncomeFloat)
    {
        if (!recalculateTaxedIncome || !workDaysInMonth || !(form.DayStart || form.DayEnd)) {
            return taxedIncomeFloat
        }

        return taxedIncomeFloat / workDaysInMonth * form.WorkDaysTotal
    }

</script>

<main>
    <AlertsBanner/>

    <div id="home-page-block-right" class="input-box">
        <div class="alert-small">
            <span>Ако искате да генерирате Декларация 1, въведете дохода си във формата отляво или проверете <a href="#/data">въведените данни</a>.</span>
        </div>

        <DeclarationSix/>
        <Taxes/>

    </div>

    <div class="input-box" id="home-page-input-box">
        <h2>Въведи данни за доходи</h2>

        <div class="form-row form-row-first">
            <div class="form-group checkbox-group">
                <input id="IsMonthSkipped" type="checkbox" bind:checked={form.IsMonthSkipped} />
                <label class='checkbox-label' for="IsMonthSkipped">Не съм упражнявал дейност през месеца</label>
                <button
                        type="button"
                        class="info-icon-btn"
                        on:click={() => showSkippedMonthInfo = !showSkippedMonthInfo}
                        aria-label="Информация"
                >
                    <InfoIcon color="#444" size="16"/>
                </button>
                {#if showSkippedMonthInfo}
                    <div class="info-popup" transition:fade={{duration: 200}}>
                        Отбележете тази опция само ако сте прекъснали дейност с подадена декларация ОКД-5 в НАП.
                        За месеци с прекъсната дейност Декларация 1 не се подава.
                    </div>
                {/if}
            </div>
        </div>

        <div class="form-row">
            <div class="form-group">
                <label for="Month">Месец</label>
                <select class="input" required id="Month" bind:value={form.Month} on:change={recalculateWorkDays}>
                    <option value="1">Януари</option>
                    <option value="2">Февруари</option>
                    <option value="3">Март</option>
                    <option value="4">Април</option>
                    <option value="5">Май</option>
                    <option value="6">Юни</option>
                    <option value="7">Юли</option>
                    <option value="8">Август</option>
                    <option value="9">Септември</option>
                    <option value="10">Октомври</option>
                    <option value="11">Ноември</option>
                    <option value="12">Декември</option>
                </select>
            </div>
        </div>

        <div class="form-row">
            <div class="form-group">
                <label for="Year">Година</label>
                <input class="input" min="2026" required id="Year" type="number" bind:value={form.Year} on:change={recalculateWorkDays}/>
            </div>
        </div>

        <div class="form-row">
            <div class="form-group">
                <label for="MonthIncome">Доход за месец</label>
                <input class="input" min="0" required disabled={form.IsMonthSkipped}
                       id="MonthIncome" type="text" bind:value={form.MonthIncome} on:change={onGrossIncomeChange}/>
            </div>
        </div>

        <div class="form-row">
            <div class="form-group">
                <label for="TaxedIncome">Осигурителен доход</label>
                <input class="input" min="0" required disabled={form.IsMonthSkipped}
                       id="TaxedIncome" type="text" bind:value={form.TaxedIncome}/>

                <button class="btn btn-small" on:click={setMinIncome}>
                    <span><ArrowBigDown color="#444" size="16"/> Мин</span>
                </button>

                <button class="btn btn-small" on:click={setMaxIncome}>
                    <span><ArrowBigUp color="#444" size="16"/> Макс</span>
                </button>

                <button
                        type="button"
                        class="info-icon-btn"
                        on:click={() => showInsuranceIncomeInfo = !showInsuranceIncomeInfo}
                        aria-label="Информация"
                >
                    <InfoIcon color="#444" size="16"/>
                </button>
                {#if showInsuranceIncomeInfo}
                    <div class="info-popup info-popup-wide" transition:fade={{duration: 200}}>
                        Изберете осигурителен доход между минималния и максималния.<br>
                        В "Годишно изравняване" можете да изчислите окончателния осигурителен доход за годината.
                    </div>
                {/if}
            </div>
        </div>

        <div class="form-row">
            <div class="form-group">
                <label for="WorkDaysTotal">Общо работни дни</label>
                <input class="input" disabled={form.IsMonthSkipped} min="0" max="31"
                       id="WorkDaysTotal" type="number" bind:value={form.WorkDaysTotal}/> {#if workDaysInMonth}<span class="small">от {workDaysInMonth}</span>{/if}

                <div class="info">Проверете работни дни:<br/><a href="#"
                                                          on:click={function(e){
                                                              BrowserOpenURL('https://kik-info.com/spravochnik/calendar/' + form.Year);
                                                              e.preventDefault();
                                                          }}
                >
                    https://kik-info.com/spravochnik/calendar/{form.Year}
                </a></div>
            </div>
        </div>

        <div class="form-row">
            <div class="form-group checkbox-group">
                <input id="ShowSickLeave" disabled={form.IsMonthSkipped} type="checkbox" on:change={(e) => {
                    document.getElementById('SickLeaveFieldset').style.display = e.target.checked ? 'block' : 'none';
                    if (!e.target.checked) {
                      form.WorkDaysSickLeave = 0;
                    }
                }}/>

                <label class='checkbox-label' for="ShowSickLeave">Бях в болничен</label>
            </div>
        </div>

        <fieldset id="SickLeaveFieldset" style="display: none;">
            <div class="form-row">
                <div class="form-group">
                    <label for="WorkDaysSickLeave">Дни в болничен</label>
                    <input class="input" min="0" max="31" id="WorkDaysSickLeave" type="number"
                           bind:value={form.WorkDaysSickLeave}/>
                </div>
            </div>
        </fieldset>

        <div class="form-row">
            <div class="form-group checkbox-group">
                <input disabled={form.IsMonthSkipped} id="AddStartOrEnd" type="checkbox" on:change={(e) => {
        document.getElementById('AddStartOrEndFieldset').style.display = e.target.checked ? 'block' : 'none';
        if (!e.target.checked) {
          form.DayStart = 0;
          form.DayEnd = 0;
        }
      }}/>
                <label class='checkbox-label' for="AddStartOrEnd">Приключвам или започвам дейност този месец</label>
            </div>
        </div>

        <fieldset id="AddStartOrEndFieldset" style="display: none;">
            <div class="form-row">
                <div class="form-group">
                    <label for="DayStart">Начален ден на дейност</label>
                    <input class="input" id="DayStart" type="number" min="0" max="31" bind:value={form.DayStart} on:change={recalculateWorkDays} />
                    <div class="info">Само ако започвате дейност през този месец</div>
                </div>

            </div>

            <div class="form-row">
                <div class="form-group">
                    <label for="DayEnd">Краен ден на дейност</label>
                    <input class="input" id="DayEnd" type="number" min="0" max="31" bind:value={form.DayEnd} on:change={recalculateWorkDays} />
                    <div class="info">Само ако приключвате дейност през този месец</div>
                </div>
            </div>

            <div class="form-row">
                <div class="form-group checkbox-group">
                    <input id="RecalculateTaxedIncome" type="checkbox" bind:checked={recalculateTaxedIncome} />
                    <label class="checkbox-label" for="RecalculateTaxedIncome">Изчисли осигурителния доход пропорционално на работните дни</label>
                </div>
            </div>
        </fieldset>

        <div class="form-row">
            <div class="form-group submit-group">
                <button class="btn btn-large" on:click={saveIncome}>
                    <span><Save color="#444" size="20"/> Добави</span>
                </button>
            </div>
        </div>
        {#if declarationResult}
            <div class="alert success" in:fade={{duration:300}} out:fade={{duration:800}}>
                <CircleCheck color="#748733" size="20"/>
                {declarationResult}
            </div>

            {#if !form.IsMonthSkipped}
            <div in:fade={{duration:300}}>
                <button class="btn" on:click={generateDeclarationOne}>
                    <span><BookText color="#444" size="20"/> Генерирай Декларация 1 за {form.Month}/{form.Year}</span>
                </button>
            </div>
            {/if}
        {/if}
    </div>

    <div class="clearfix"></div>

    <Info/>
</main>

<style>
    #home-page-block-right {
        float: right;
        padding-left: 20px;
        width: 35%;
    }

    #home-page-input-box h2 {
        margin-bottom: 0;
    }

    #home-page-input-box label {
        width: 160px;
    }

    #home-page-input-box div.info {
        padding-left: 170px;
    }

    #home-page-input-box .checkbox-group {
        padding-left: 170px;
    }

    #home-page-input-box label.checkbox-label {
        width: auto;
    }

    .form-row-first {
        margin-top: 20px;
    }

</style>
