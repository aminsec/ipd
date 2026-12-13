package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type prefixOverview struct {
	Status string `json:"status"`
	Data   struct {
		Resource  string `json:"resource"`
		Announced bool   `json:"announced"`
		ASNs      []struct {
			ASN    int    `json:"asn"`
			Holder string `json:"holder"`
		} `json:"asns"`
		Block struct {
			Resource string `json:"resource"`
			Name     string `json:"name"`
			Desc     string `json:"desc"`
		} `json:"block"`
	} `json:"data"`
}

type ASN struct {
	ASN    int    `json:"asn"`
	Holder string `json:"holder"`
}

type Result struct {
	IP          string `json:"ip"`
	PTR         string `json:"ptr,omitempty"`
	Announced   bool   `json:"announced"`
	ASNs        []ASN  `json:"asns"`
	Prefix      string `json:"prefix,omitempty"`
	Description string `json:"description,omitempty"`
	Error       string `json:"error,omitempty"`
}

var client = &http.Client{Timeout: 10 * time.Second}

func lookup(ip string) (Result, error) {
	res := Result{IP: ip, ASNs: []ASN{}}

	if net.ParseIP(ip) == nil {
		return res, errors.New("invalid IP")
	}

	endpoint := "https://stat.ripe.net/data/prefix-overview/data.json?resource=" + url.QueryEscape(ip)

	resp, err := client.Get(endpoint)
	if err != nil {
		return res, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return res, fmt.Errorf("API returned status %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return res, fmt.Errorf("reading response failed: %w", err)
	}

	var info prefixOverview
	if err := json.Unmarshal(body, &info); err != nil {
		return res, fmt.Errorf("could not unmarshal json: %w", err)
	}
	if info.Status != "ok" {
		return res, fmt.Errorf("API status: %s", info.Status)
	}

	if names, err := net.LookupAddr(ip); err == nil && len(names) > 0 {
		res.PTR = strings.TrimSuffix(names[0], ".")
	}

	res.Announced = info.Data.Announced
	for _, a := range info.Data.ASNs {
		res.ASNs = append(res.ASNs, ASN{ASN: a.ASN, Holder: a.Holder})
	}
	res.Prefix = info.Data.Resource
	res.Description = info.Data.Block.Name

	return res, nil
}

func printText(r Result) {
	fmt.Println("IP: " + r.IP)
	if r.PTR != "" {
		fmt.Println("PTR: " + r.PTR)
	}

	fmt.Println("ASN:")
	if len(r.ASNs) == 0 {
		fmt.Println("   (not announced)")
	}
	for _, a := range r.ASNs {
		fmt.Printf("   Num:  AS%d\n", a.ASN)
		fmt.Printf("   Name: %s\n", a.Holder)
	}

	fmt.Println("CIDR:")
	fmt.Printf("   Range: %s\n", r.Prefix)
	if r.Description != "" {
		fmt.Printf("   Desc:  %s\n", r.Description)
	}
}

func main() {
	jsonOut := flag.Bool("json", false, "output JSON (one object per line)")
	flag.Parse()

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)

	scanner := bufio.NewScanner(os.Stdin)
	first := true
	failed := false

	for scanner.Scan() {
		ip := strings.TrimSpace(scanner.Text())
		if ip == "" {
			continue
		}

		res, err := lookup(ip)
		if err != nil {
			failed = true
			res.Error = err.Error()
		}

		if *jsonOut {
			enc.Encode(res)
			continue
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", ip, err)
			continue
		}
		if !first {
			fmt.Println()
		}
		first = false
		printText(res)
	}

	if failed {
		os.Exit(1)
	}
}
