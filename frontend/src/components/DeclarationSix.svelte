<script lang="ts">
    import {BookText, Check, CircleCheck, Eye, EyeOff, Save} from "lucide-svelte";
    import {GenerateDeclarationSix, PreviewDeclarationSix} from "../../wailsjs/go/main/App";
    import {MONEY_DIVIDER} from "../constants";
    import {moneyToCents} from "../functions";
    import {fade} from 'svelte/transition';
    import {main} from "../../wailsjs/go/models";
    import {numberWithSpaces} from "../common_functions";
    import SocialSecurityParts = main.SocialSecurityParts;

    let declarationSixValues = {
        PensionPartOne: 0,
        PensionPartTwo: 0,
        HealthInsurance: 0,
    };
    let declarationSixResult = "";

    let declarationSixForm = {
        Year: new Date().getFullYear(),
    }

    let isTableByMonthDisplayed = false

    let byMonth: Record<number, SocialSecurityParts> = [];

    function previewDeclarationSix(): void {
        PreviewDeclarationSix(declarationSixForm.Year).then(function (result) {
            if (result.SocialSecurityParts.PensionPartOneCents) {
                declarationSixValues.PensionPartOne = result.SocialSecurityParts.PensionPartOneCents / MONEY_DIVIDER
                declarationSixValues.PensionPartTwo = result.SocialSecurityParts.PensionPartTwoCents / MONEY_DIVIDER
                declarationSixValues.HealthInsurance = result.SocialSecurityParts.HealthInsuranceCents / MONEY_DIVIDER

                byMonth = result.ByMonth
            }
        });
    }

    function generateDeclarationSix(): void {
        let sums = {
            PensionPartOneCents: moneyToCents(declarationSixValues.PensionPartOne.toString()),
            PensionPartTwoCents: moneyToCents(declarationSixValues.PensionPartTwo.toString()),
            HealthInsuranceCents: moneyToCents(declarationSixValues.HealthInsurance.toString()),
        }
        GenerateDeclarationSix(declarationSixForm.Year, sums).then((result) => (declarationSixResult = result));
    }

    function toggleDeclarationSixMonthlyTable() {
        isTableByMonthDisplayed = !isTableByMonthDisplayed;
    }
</script>

<div id="declaration-six-box">
    <div class="form-row">
        <div class="form-group">
            <button class="btn"
                    on:click={() => {document.getElementById('declaration-six-block').style.display = 'block';}}>
                <span><BookText color="#444" size="20"/> Генерирай Декларация 6</span>
            </button>

            <div id="declaration-six-block" class="hidden-form-block" style="display: none;">
                <div class="alert-small">Декларация 6 се подава до 30 април, по ЕГН</div>

                Година <input type="number" id="declaration-six-year" class="year-input"
                              bind:value={declarationSixForm.Year}/>

                <button class="btn btn-small" on:click={previewDeclarationSix}>
                    <span><Check color="#444" size="20"/></span>
                </button>
            </div>

            {#if declarationSixValues.PensionPartOne}
                <div class="alert alert-info" id="declaration-six-result">

                    <div class="paid-insurance-row">Дължими осигурителни вноски:</div>

                    <div class="paid-insurance-row">
                        <label class="paid-insurance-label">ДОО: </label><input
                            class="paid-insurance-input" type="text"
                            bind:value={declarationSixValues.PensionPartOne}
                    />
                    </div>
                    <div class="paid-insurance-row">
                        <label class="paid-insurance-label">ДЗПО: </label><input
                            class="paid-insurance-input" type="text"
                            bind:value={declarationSixValues.PensionPartTwo}
                    />
                    </div>
                    <div class="paid-insurance-row">
                        <label class="paid-insurance-label">НЗОК: </label><input
                            class="paid-insurance-input" type="text"
                            bind:value={declarationSixValues.HealthInsurance}
                    />
                    </div>

                    <div id="declaration-six-buttons">
                        <button class="btn btn-small" id="button-view-declaration-six-table"
                                on:click={toggleDeclarationSixMonthlyTable}>

                            <span>
                                {#if isTableByMonthDisplayed}<EyeOff color="#444" size="16"/>{:else}<Eye color="#444"
                                                                                                   size="16"/>{/if}Данни по месеци
                            </span>
                        </button>

                        <button class="btn btn-small" id="button-generate-declaration"
                                on:click={generateDeclarationSix}>
                            <span><Save color="#444" size="20"/>Запази файл</span>
                        </button>
                    </div>

                    {#if isTableByMonthDisplayed}
                        <table class="table" in:fade={{duration:300}} out:fade={{duration:800}}>
                            <thead>
                            <tr>
                                <td></td>
                                <td>ДОО</td>
                                <td>ДЗПО</td>
                                <td>НЗОК</td>
                            </tr>
                            </thead>
                            <tbody>
                            {#if byMonth}
                                {#each Object.entries(byMonth) as [monthIndex, monthRow]}
                                    <tr>
                                        <td>{monthIndex}</td>
                                        <td>{numberWithSpaces(monthRow.PensionPartOneCents / MONEY_DIVIDER)}</td>
                                        <td>{numberWithSpaces(monthRow.PensionPartTwoCents / MONEY_DIVIDER)}</td>
                                        <td>{numberWithSpaces(monthRow.HealthInsuranceCents / MONEY_DIVIDER)}</td>
                                    </tr>
                                {/each}
                            {/if}
                            </tbody>
                        </table>
                    {/if}
                </div>
            {/if}

            {#if declarationSixResult}
                <div class="alert success" in:fade={{duration:300}} out:fade={{duration:500}}>
                    <CircleCheck color="#748733" size="20"/>
                    {declarationSixResult}
                </div>
            {/if}
        </div>
    </div>
</div>

<style>
    #declaration-six-box {
        padding-top: 20px;
    }

    #declaration-six-block .alert-small {
        margin: 10px 0;
    }

    .paid-insurance-input {
        width: 60px;
    }

    label.paid-insurance-label {
        width: 50px;
    }

    .paid-insurance-row {
        padding-bottom: 5px;
    }

    #declaration-six-buttons {
        margin: 15px 0;
    }

    #button-generate-declaration {
        margin-left: 20px;
    }
</style>