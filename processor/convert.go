package processor

import (
	"errors"
	"fmt"
	"strings"
)

//-- auto-generated definition
//create table organizations
//(
//    organization_id              STRING(32) not null
//        constraint PRIMARY_KEY
//        primary key,
//    custom_domain                STRING(256)
//        constraint organizations_by_custom_domain_unique
//        unique,
//    cloudflare_hostname_id       STRING(36),
//    created_at                   TIMESTAMP(35) not null,
//    updated_at                   TIMESTAMP(35) not null,
//    iframe_host_white_list       ARRAY<STRING(256) >,
//    iframe_allow_all_host        BOOL(0),
//    enable_custom_domain         BOOL(0),
//    default_tracking_page_id     STRING(32),
//    enable_apple_wallet          BOOL(0),
//    apple_wallet_banner_position STRING(32),
//    allow_enable_mkt_sms         BOOL(0),
//    mkt_sms_default_disclaimer   STRING(2621440)
//);

const (
	noteFlag             = "--"
	leftParenthesisFlag  = "("
	rightParenthesisFlag = ")"
)

func convert(ddlStr string) error {
	splitDDLArray := strings.Split(ddlStr, ",")
	if len(splitDDLArray) == 0 {
		return errors.New("split ddl error")
	}
	splitDDLArray[0] = removeUnlessStrFromBeginDDL(splitDDLArray[0])
	splitDDLArray[len(splitDDLArray)-1] = removeUnlessStrFromEndDDL(splitDDLArray[len(splitDDLArray)-1])
	//removeBeginSpaceDDL := removeArrayBeginSpace(splitDDL)
	//removeNoteDDL := removeNote(removeBeginSpaceDDL)
	for _, s := range splitDDLArray {
		fmt.Println(s)
	}
	return nil
}

func removeUnlessStrFromBeginDDL(str string) string {
	i := strings.Index(str, leftParenthesisFlag)
	return str[i+1:]
}

func removeUnlessStrFromEndDDL(str string) string {
	i := strings.LastIndex(str, rightParenthesisFlag)
	if i == -1 {
		return str
	}
	return str[:i]
}

//	func checkOperator() {
//		trimSpaceStr := strings.TrimLeftFunc(s, func(r rune) bool {
//			return r == ' '
//		})
//	}
func removeArrayBeginSpace(strArray []string) []string {
	results := make([]string, 0, len(strArray))
	for _, s := range strArray {
		results = append(results, trimStrBeginSpace(s))
	}
	return results
}

func removeNote(strArray []string) []string {
	results := make([]string, 0, len(strArray))
	for _, s := range strArray {
		trimSpaceStr := trimStrBeginSpace(s)
		if !strings.HasPrefix(trimSpaceStr, noteFlag) {
			results = append(results, s)
		}
	}
	return results
}

func trimStrBeginSpace(str string) string {
	return strings.TrimLeftFunc(str, func(r rune) bool {
		return r == ' '
	})
}
