package blackjack

import "slices"

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch card {
    case "ace":
        return 11
    case "two":
        return 2
    case "three":
        return 3
    case "four":
        return 4
    case "five":
        return 5
    case "six":
        return 6
    case "seven":
        return 7
    case "eight":
        return 8
    case "nine":
        return 9
    case "ten":
        fallthrough
    case "jack":
        fallthrough
    case "queen":
        fallthrough
    case "king":
        return 10
    default:
        return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	val1 := ParseCard(card1)
    val2 := ParseCard(card2)
    dVal := ParseCard(dealerCard)

    switch {
    case val1 == 11 && val2 == 11:
        return "P"
    case val1 + val2 == 21:
        if slices.Contains([]int{11, 10}, dVal) {
            return "S"
        } else {
            return "W"
        }
    case val1 + val2 >= 17 && val1 + val2 <= 20:
        return "S"
    case val1 + val2 >= 12 && val1 + val2 <= 16:
        if dVal >= 7 {
            return "H"
        } else {
            return "S"
        }
    default:
        return "H"
    }
}
