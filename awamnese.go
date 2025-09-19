// imc_anamnese.go
package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func readLine(prompt string, r *bufio.Reader) string {
	fmt.Print(prompt)
	text, _ := r.ReadString('\n')
	return strings.TrimSpace(text)
}

func parseFloatInput(prompt string, r *bufio.Reader) (float64, error) {
	for {
		val := readLine(prompt, r)
		if val == "" {
			return 0, fmt.Errorf("entrada vazia")
		}
		f, err := strconv.ParseFloat(strings.ReplaceAll(val, ",", "."), 64)
		if err != nil {
			fmt.Println("Valor inválido. Tente novamente (use . ou , como separador decimal).")
			continue
		}
		return f, nil
	}
}

func parseIntInput(prompt string, r *bufio.Reader) (int, error) {
	for {
		val := readLine(prompt, r)
		if val == "" {
			return 0, fmt.Errorf("entrada vazia")
		}
		i, err := strconv.Atoi(val)
		if err != nil {
			fmt.Println("Valor inválido. Digite um inteiro.")
			continue
		}
		return i, nil
	}
}

func classificarIMC(imc float64) string {
	switch {
	case imc < 18.5:
		return "Abaixo do peso"
	case imc >= 18.5 && imc < 25:
		return "Peso normal"
	case imc >= 25 && imc < 30:
		return "Sobrepeso"
	default:
		return "Obesidade"
	}
}

func ensureCSVHeader(path string, hdr []string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		w := csv.NewWriter(f)
		if err := w.Write(hdr); err != nil {
			return err
		}
		w.Flush()
	}
	return nil
}

func appendCSV(path string, record []string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write(record); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}

func main() {
	r := bufio.NewReader(os.Stdin)
	fmt.Println("=== IMC + Anamnese (imc_anamnese.go) ===")
	nome := readLine("Nome: ", r)
	if nome == "" {
		fmt.Println("Nome não pode ser vazio. Encerrando.")
		return
	}

	idade, _ := parseIntInput("Idade (anos): ", r)

	peso, _ := parseFloatInput("Peso (kg): ", r)
	altura, _ := parseFloatInput("Altura (m) - exemplo 1.75: ", r)

	if altura <= 0 {
		fmt.Println("Altura inválida. Encerrando.")
		return
	}

	imc := peso / (altura * altura)
	imcStr := fmt.Sprintf("%.2f", imc)
	classificacao := classificarIMC(imc)

	fmt.Println("\n--- Perguntas de anamnese rápida ---")
	queixa := readLine("Queixa principal: ", r)
	comorb := readLine("Comorbidades conhecidas (ex: hipertensão, diabetes) - separar por ; se várias: ", r)
	medic := readLine("Medicações em uso: ", r)
	alerg := readLine("Alergias: ", r)
	tabaco := readLine("Fuma? (sim/não) - se sim, quantos/dia: ", r)
	outros := readLine("Observações adicionais: ", r)

	agora := time.Now().Format(time.RFC3339)

	// Mostrar resumo
	fmt.Println("\n=== Resumo da Anamnese ===")
	fmt.Printf("Data: %s\n", agora)
	fmt.Printf("Nome: %s\n", nome)
	fmt.Printf("Idade: %d\n", idade)
	fmt.Printf("Peso: %.2f kg\n", peso)
	fmt.Printf("Altura: %.2f m\n", altura)
	fmt.Printf("IMC: %s (%s)\n", imcStr, classificacao)
	fmt.Println("Queixa principal:", queixa)
	fmt.Println("Comorbidades:", comorb)
	fmt.Println("Medicações:", medic)
	fmt.Println("Alergias:", alerg)
	fmt.Println("Tabagismo:", tabaco)
	fmt.Println("Observações:", outros)

	// Salvar em CSV
	dir := "."
	filename := "anamneses.csv"
	path := filepath.Join(dir, filename)
	header := []string{"data", "nome", "idade", "peso_kg", "altura_m", "imc", "classificacao", "queixa_principal", "comorbidades", "medicacoes", "alergias", "tabagismo", "observacoes"}

	if err := ensureCSVHeader(path, header); err != nil {
		fmt.Println("Erro ao criar arquivo CSV:", err)
		return
	}

	record := []string{
		agora,
		nome,
		strconv.Itoa(idade),
		fmt.Sprintf("%.2f", peso),
		fmt.Sprintf("%.2f", altura),
		imcStr,
		classificacao,
		queixa,
		comorb,
		medic,
		alerg,
		tabaco,
		outros,
	}

	if err := appendCSV(path, record); err != nil {
		fmt.Println("Erro ao salvar CSV:", err)
		return
	}

	fmt.Printf("\nAnamnese salva em %s\n", path)
}
