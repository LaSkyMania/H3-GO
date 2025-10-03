package pirate

import (
	"errors"
	"os"
	"strings"
)

type Pirate struct {
	Name  string
	Prime string
	Img   string
}

type Saver interface {
	Save(p Pirate) error
}

func New(name, prime, img string) (*Pirate, error) {
	name = strings.TrimSpace(name)
	prime = strings.TrimSpace(prime)
	img = strings.TrimSpace(img)
	if name == "" {
		return nil, errors.New("nom vide")
	}
	name = strings.ToUpper(name)
	if prime == "" {
		return nil, errors.New("prime vide")
	} else {
		var newPrime strings.Builder
		n := len(prime)
		for i, c := range prime {
			newPrime.WriteRune(c)
			if (n-i-1)%3 == 0 && i != n-1 {
				newPrime.WriteRune(',')
			}
		}
		prime = newPrime.String()
	}
	if _, err := os.Stat(img); err != nil {
		return nil, err
	}
	return &Pirate{Name: name, Prime: prime, Img: img}, nil
}
