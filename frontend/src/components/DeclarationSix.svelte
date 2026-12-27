<script lang="ts">
    import {BookText, Check, CircleCheck, Eye, EyeOff, InfoIcon, Save, ArrowBigLeft} from "lucide-svelte";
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
        Total: "0",
    };

    let declSixAlignedValues = {
        PensionPartOne: 0,
        PensionPartTwo: 0,
        HealthInsurance: 0,
        Total: "0",
    };

    let declarationSixResult = "";

    let declarationSixForm = {
        Year: new Date().getFullYear(),
    }

    let isTableByMonthDisplayed = false

    let byMonth: Record<number, SocialSecurityParts> = [];

    let isCorrectionDecl6 = false
    let showDecl6CorrectionInfo = false

    function previewDeclarationSix(): void {
        PreviewDeclarationSix(declarationSixForm.Year).then(function (result) {
            if (result.SocialSecurityParts.PensionPartOneCents || result.Aligned.PensionPartOneCents) {
                declarationSixValues.PensionPartOne = result.SocialSecurityParts.PensionPartOneCents / MONEY_DIVIDER
                declarationSixValues.PensionPartTwo = result.SocialSecurityParts.PensionPartTwoCents / MONEY_DIVIDER
                declarationSixValues.HealthInsurance = result.SocialSecurityParts.HealthInsuranceCents / MONEY_DIVIDER

                calculateDeclSixSum()

                // Yearly alignment
                declSixAlignedValues.PensionPartOne = result.Aligned.PensionPartOneCents / MONEY_DIVIDER
                declSixAlignedValues.PensionPartTwo = result.Aligned.PensionPartTwoCents / MONEY_DIVIDER
                declSixAlignedValues.HealthInsurance = result.Aligned.HealthInsuranceCents / MONEY_DIVIDER

                declSixAlignedValues.Total = (declSixAlignedValues.PensionPartOne + declSixAlignedValues.PensionPartTwo + declSixAlignedValues.HealthInsurance).toFixed(2)

                byMonth = result.ByMonth
            }
        });
    }

    function fillSumPensionPartOne() {
        declarationSixValues.PensionPartOne = declSixAlignedValues.PensionPartOne
        calculateDeclSixSum()
    }

    function fillSumPensionPartTwo() {
        declarationSixValues.PensionPartTwo = declSixAlignedValues.PensionPartTwo
        calculateDeclSixSum()
    }

    function fillSumHealthInsurance() {
        declarationSixValues.HealthInsurance = declSixAlignedValues.HealthInsurance
        calculateDeclSixSum()
    }

    function calculateDeclSixSum() {
        declarationSixValues.Total = (declarationSixValues.PensionPartOne + declarationSixValues.PensionPartTwo + declarationSixValues.HealthInsurance).toFixed(2)
    }

    function generateDeclarationSix(): void {
        let sums = {
            PensionPartOneCents: moneyToCents(declarationSixValues.PensionPartOne.toString()),
            PensionPartTwoCents: moneyToCents(declarationSixValues.PensionPartTwo.toString()),
            HealthInsuranceCents: moneyToCents(declarationSixValues.HealthInsurance.toString()),
        }
        GenerateDeclarationSix(declarationSixForm.Year, sums, isCorrectionDecl6).then((result) => (declarationSixResult = result));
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

            {#if declarationSixValues.PensionPartOne || declSixAlignedValues.PensionPartOne}
                <div class="alert alert-info" id="declaration-six-result">

                    <div>Дължими осигурителни вноски</div>
                    <p>
                    <small>
                        По дефолт в полета са въведени вече платените суми.
                        Можете да ги промените ръчно или да ги попълните от изравнените суми за годината (в дясната колона) като натиснете стрелкичка.
                    </small>
                    </p>
                    <table id="decl-6-preview-table">
                        <tr>
                            <td>ДОО:</td>
                            <td>
                                <input
                                        class="paid-insurance-input" type="text"
                                        bind:value={declarationSixValues.PensionPartOne} />
                            </td>
                            <td>
                                {#if declSixAlignedValues.PensionPartOne}
                                    <button on:click={fillSumPensionPartOne} class="fill-sum btn btn-small">
                                        <ArrowBigLeft color="#444" size="16"/>
                                    </button>
                                    <span>{declSixAlignedValues.PensionPartOne}</span>
                                {/if}
                            </td>
                        </tr>
                        <tr>
                            <td>ДЗПО:</td>
                            <td>
                                <input
                                        class="paid-insurance-input" type="text"
                                        bind:value={declarationSixValues.PensionPartTwo}/>
                            </td>
                            <td>
                                {#if declSixAlignedValues.PensionPartTwo}
                                    <button on:click={fillSumPensionPartTwo} class="fill-sum btn btn-small">
                                        <ArrowBigLeft color="#444" size="16"/>
                                    </button>
                                    <span>{declSixAlignedValues.PensionPartTwo}</span>
                                {/if}
                            </td>
                        </tr>
                        <tr>
                            <td>НЗОК:</td>
                            <td>
                                <input
                                        class="paid-insurance-input" type="text"
                                        bind:value={declarationSixValues.HealthInsurance}/>
                            </td>
                            <td>
                                {#if declSixAlignedValues.HealthInsurance}
                                <button on:click={fillSumHealthInsurance} class="fill-sum btn btn-small"><ArrowBigLeft color="#444" size="16"/></button>
                                <span>{declSixAlignedValues.HealthInsurance}</span>
                                    {/if}
                            </td>
                        </tr>
                        <tr>
                            <td>Общо:</td>
                            <td>{numberWithSpaces(declarationSixValues.Total)}</td>
                            <td style="padding-left:52px">{numberWithSpaces(declSixAlignedValues.Total)}</td>
                        </tr>

                    </table>

                    <div id="declaration-six-buttons">

                        <button class="btn btn-small" id="button-generate-declaration"
                                on:click={generateDeclarationSix}>
                            <span><Save color="#444" size="20"/>Запази файл</span>
                        </button>


                        <input id="isCorrectionDecl6" type="checkbox" bind:checked={isCorrectionDecl6}
                               class="checkbox"/>
                        <label class='checkbox-label' id="label-decl6-correction"
                               for="isCorrectionDecl6">Корекция</label>
                        <button
                                type="button"
                                class="info-icon-btn"
                                on:click={() => showDecl6CorrectionInfo = !showDecl6CorrectionInfo}
                                aria-label="Информация"
                        >
                            <InfoIcon color="#444" size="16"/>
                        </button>

                        {#if showDecl6CorrectionInfo}
                            <div class="info-popup" transition:fade={{duration: 200}}>
                                Коригираща декларация 6 се подава до 30 април на следваща година
                                (след това - само с разрешение на НАП/НОИ) за <b>намаляване</b> на размера на
                                декларирани задължения.<br>
                                При <b>увеличаване</b> на размера на декларирано задължение <b>не се подава</b>
                                декларация с код корекция,
                                а се подава нова декларация, в която се попълва само размерът на установената
                                положителна разлика за съответното задължение.
                            </div>
                        {/if}
                    </div>

                    <button class="btn btn-small" id="button-view-declaration-six-table"
                            on:click={toggleDeclarationSixMonthlyTable}>

                            <span>
                                {#if isTableByMonthDisplayed}<EyeOff color="#444" size="16"/>{:else}<Eye color="#444"
                                                                                                         size="16"/>{/if}
                                Платени осигуровки по месец
                            </span>
                    </button>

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
        width: 65px;
    }

    #declaration-six-buttons {
        margin: 15px 0 20px 0;
    }

    #button-generate-declaration {
        margin-right: 10px;
    }

    #button-view-declaration-six-table span {
        font-size: 0.9em;
    }

    button.fill-sum.btn-small {
        line-height:12px;
        padding:6px 2px 6px 6px;
        text-align: center;
        margin-right: 8px;
    }
</style>