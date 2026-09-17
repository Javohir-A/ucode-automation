package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	sdk "github.com/ucode-io/ucode_sdk"
)

const targetPhone = "+998912700033"

func main() {
	appID := "P-6bbsV1JWvJ40OLnjOoHUflFUhkPShC6E"
	ucode := sdk.New(&sdk.Config{
		AppId:          appID,
		BaseURL:        "https://api.admin.u-code.io",
		ProjectId:      "96d5b3ba-54ae-442c-8c15-f751741c3c6a",
		RequestTimeout: 30 * time.Second,
	})

	peopleResponse, _, err := ucode.Items("person").GetList().Page(1).Limit(1000).Exec()
	if err != nil {
		panic(err)
	}

	usersResponse, _, err := ucode.Items("users").GetList().Page(1).Limit(1000).Exec()
	if err != nil {
		panic(err)
	}

	usersByID := make(map[string]map[string]any, len(usersResponse.Data.Data.Response))
	for _, user := range usersResponse.Data.Data.Response {
		usersByID[fmt.Sprint(user["guid"])] = user
	}

	apply := os.Getenv("APPLY") == "true"
	for _, person := range peopleResponse.Data.Data.Response {
		role := strings.ToLower(fmt.Sprint(person["role_id_data"].(map[string]any)["name"]))
		phone := strings.ReplaceAll(fmt.Sprint(person["phone_number"]), " ", "")
		phone = strings.NewReplacer("(", "", ")", "", "-", "").Replace(phone)

		if role == "parent" || role == "student" {
			continue
		}

		guid := fmt.Sprint(person["guid"])
		user, ok := usersByID[guid]
		if !ok {
			fmt.Printf("skip %s: matching users record not found\n", guid)
			continue
		}

		fmt.Printf("%s %s (%s)\n", map[bool]string{true: "updating", false: "would update"}[apply], guid, role)
		// if !apply {
		// 	continue
		// }

		// A complete users update with FaaS enabled also updates Ucode auth-service.
		user["phone"] = nil
		res, _, err := ucode.Items("users").Update(user).DisableFaas(false).ExecSingle()
		if err != nil {
			fmt.Printf("users/auth update failed for %s: %v\n", guid, err)
			continue
		}
		fmt.Printf("Updated: %+v", res)

		// Preserve the complete person object and only clear its phone field.
		person["phone_number"] = nil
		if _, _, err = ucode.Items("person").Update(person).DisableFaas(true).ExecSingle(); err != nil {
			fmt.Printf("person update failed for %s: %v\n", guid, err)
			continue
		}

		fmt.Printf("updated %s\n", guid)
	}
}
