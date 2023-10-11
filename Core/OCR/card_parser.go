package ocr

import (
	log "Telegram/Core/Log"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/theplant/luhn"
)

const (
	CARD_EXPIRED = "EXPIRED"
)

var (
	ConfusedLetters = map[string]int{
		"A": 4,
		"B": 8,
		"C": 0,
		"E": 3,
		"G": 6,
		"I": 1,
		"L": 1,
		"O": 0,
		"S": 5,
		"T": 7,
		"Z": 2,
	}
)

func (in *Instance) VerifyCard(s string) bool {
	n, err := strconv.Atoi(s)

	if err != nil {
		log.LogError(log.GetStackTrace(), err.Error())
		return false
	}

	return luhn.Valid(n)
}

func (in *Instance) ParseCard(card string) (r string) {
	card = strings.TrimSuffix(card, " ")

	segments := strings.Fields(card)

	if len(segments) < 4 || len(card) != 19 {
		return
	}

	for _, v := range segments {
		_, err := strconv.Atoi(v)

		if err != nil || len(v) != 4 {
			r = ""
			return
		}

		r += v
	}

	if !in.VerifyCard(r) {
		r = ""
		return
	}

	return
}

func (in *Instance) ParseExpiry(s string) (r string) {
	s = strings.TrimSuffix(s, " ")

	if strings.Contains(s, " ") || !strings.Contains(s, "/") || len(s) != 5 {
		return
	}

	for k, v := range ConfusedLetters {
		for _, letter := range s {
			if string(letter) == k {
				s = strings.ReplaceAll(s, string(letter), fmt.Sprintf("%v", v))
			}
		}
	}

	segments := strings.Split(s, "/")

	if len(segments) < 2 {
		return
	}

	for _, v := range segments {
		_, err := strconv.Atoi(v)

		if err != nil || len(v) != 2 {
			return
		}
	}

	year, _ := strconv.Atoi(segments[1])
	month, _ := strconv.Atoi(segments[0])

	expiry := time.Date(2000+year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)

	if expiry.Before(time.Now()) {
		return CARD_EXPIRED
	}

	return fmt.Sprintf("%02d%d", month, year)
}

func (in *Instance) ParseCVC(s string) (r string) {
	s = strings.TrimSuffix(s, " ")

	if len(s) != 3 {
		return
	}

	for k, v := range ConfusedLetters {
		for _, letter := range s {
			if string(letter) == k {
				s = strings.ReplaceAll(s, string(letter), fmt.Sprintf("%v", v))
			}
		}
	}

	if _, err := strconv.Atoi(s); err != nil {
		return
	}

	return s
}

func (in *Instance) Parse(n *Response) string {
	var (
		Response          strings.Builder
		Card, Expiry, CVC string
	)

	for _, v := range n.ParsedResults[0].TextOverlay.Lines {
		if card := in.ParseCard(v.LineText); card != "" {
			Card = card
		}

		if expiry := in.ParseExpiry(v.LineText); expiry != "" && expiry != CARD_EXPIRED {
			Expiry = expiry
		}

		if cvc := in.ParseCVC(v.LineText); cvc != "" {
			CVC = cvc
		}
	}

	Response.WriteString(Card + ":")
	Response.WriteString(Expiry + ":")
	Response.WriteString(CVC)

	return Response.String()
}
