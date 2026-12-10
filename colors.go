package main

import "os"

// Kolory komunikatów w terminalu. Trzymamy się utartej konwencji narzędzi
// konsolowych i serwerów: zielony = sukces/gotowe, żółty = ostrzeżenie,
// czerwony = błąd, cyjan = adresy i informacje, szary = treść drugorzędna.
// Używamy podstawowej 16-kolorowej palety ANSI, żeby kolory dopasowały się
// do motywu terminala użytkownika.
//
// Kolory są wyłączane, gdy wyjście nie jest terminalem (np. przekierowanie
// do pliku) albo gdy ustawiono zmienną NO_COLOR (https://no-color.org).
var (
	colorOut = colorsEnabled(os.Stdout)
	colorErr = colorsEnabled(os.Stderr)
)

func colorsEnabled(f *os.File) bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	return enableANSI(f)
}

func paint(on bool, code, s string) string {
	if !on {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

// Style dla standardowego wyjścia.
func cBold(s string) string   { return paint(colorOut, "1", s) }
func cDim(s string) string    { return paint(colorOut, "90", s) }
func cGreen(s string) string  { return paint(colorOut, "32", s) }
func cYellow(s string) string { return paint(colorOut, "33", s) }
func cRed(s string) string    { return paint(colorOut, "31", s) }
func cCyan(s string) string   { return paint(colorOut, "36", s) }
func cBanner(s string) string { return paint(colorOut, "1;35", s) }

// warnPrefix i errPrefix to ujednolicone etykiety ostrzeżeń i błędów.
func warnPrefix() string { return paint(colorOut, "1;33", "Uwaga:") }
func errPrefix() string  { return paint(colorErr, "1;31", "Błąd:") }

// cErr koloruje na czerwono tekst wypisywany na standardowe wyjście błędów.
func cErr(s string) string { return paint(colorErr, "31", s) }
