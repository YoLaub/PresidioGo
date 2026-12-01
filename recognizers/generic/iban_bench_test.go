package generic

import "testing"

func BenchmarkIbanScore(b *testing.B) {
	for _, iban := range []string{"GB29NWBK60161331926819", "GB29 NWBK 6016 1331 9268 19"} {
		b.Run(iban, func(b *testing.B) {
			for b.Loop() {
				if _, keep := ibanScoreFor(iban); !keep {
					b.Fatal("valid IBAN rejected")
				}
			}
		})
	}
}
