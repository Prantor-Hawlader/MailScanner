package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

type DomainResult struct {
	Domain      string
	HasMX       bool
	HasSPF      bool
	SpfRecord   string
	HasDMARC    bool
	DmarcRecord string
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord")

	for scanner.Scan() {
		domain := strings.TrimSpace(scanner.Text())
		if domain == "" {
			continue
		}
		result := checkDomain(domain)
		fmt.Printf("%s,%t,%t,%s,%t,%s\n", result.Domain, result.HasMX, result.HasSPF, result.SpfRecord, result.HasDMARC, result.DmarcRecord)
	}

}

func checkDomain(domain string) DomainResult {

	res := DomainResult{Domain: domain}
	mxRecords, err := net.LookupMX(domain)
	if err != nil {
		log.Printf("Error: %v\n", err)
	}

	if len(mxRecords) > 0 {
		res.HasMX = true
	}

	txtRecords, err := net.LookupTXT(domain)
	if err != nil {
		log.Printf("Error: %v\n", err)
	}

	for _, record := range txtRecords {
		if strings.HasPrefix(record, "v=spf1") {
			res.HasSPF = true
			res.SpfRecord = strings.ReplaceAll(record, ",", ";")
			break
		}
	}

	dmarcRecords, err := net.LookupTXT("_dmarc." + domain)
	if err != nil {
		log.Printf("Error: %v\n", err)
	}

	for _, record := range dmarcRecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			res.HasDMARC = true
			res.DmarcRecord = strings.ReplaceAll(record, ",", ";")
			break
		}
	}

	return res

}
