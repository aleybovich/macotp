package keychain

import (
	"fmt"

	"github.com/keybase/go-keychain"
)

const (
	serviceName = "macOTP"
	accountName = "seed"
)

func GetSeed() (string, error) {
	query := keychain.NewItem()
	query.SetSecClass(keychain.SecClassGenericPassword)
	query.SetService(serviceName)
	query.SetAccount(accountName)
	query.SetMatchLimit(keychain.MatchLimitOne)
	query.SetReturnData(true)
	results, err := keychain.QueryItem(query)
	if err != nil {
		return "", err
	}
	if len(results) == 0 {
		return "", fmt.Errorf("no seed found")
	}
	return string(results[0].Data), nil
}

func StoreSeed(seed string) {
	item := keychain.NewItem()
	item.SetSecClass(keychain.SecClassGenericPassword)
	item.SetService(serviceName)
	item.SetAccount(accountName)
	item.SetData([]byte(seed))
	keychain.AddItem(item)
}

func DeleteSeed() error {
	query := keychain.NewItem()
	query.SetSecClass(keychain.SecClassGenericPassword)
	query.SetService(serviceName)
	query.SetAccount(accountName)
	return keychain.DeleteItem(query)
}
