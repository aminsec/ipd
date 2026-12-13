package main

import (
	"bufio"
	"encoding/json"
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
		Resource  string `json:"resource"` // announced prefix, e.g. 131.123.0.0/16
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

var client = &http.Client{Timeout: 10 * time.Second}

func lookup(ip string) error {
	endpoint := "https://stat.ripe.net/data/prefix-overview/data.json?resource=" + url.QueryEscape(ip)

	resp, err := client.Get(endpoint)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response failed: %w", err)
	}

	var info prefixOverview
	if err := json.Unmarshal(body, &info); err != nil {
		return fmt.Errorf("could not unmarshal json: %w", err)
	}
	if info.Status != "ok" {
		return fmt.Errorf("API status: %s", info.Status)
	}

	fmt.Println("IP: " + ip)

	if names, err := net.LookupAddr(ip); err == nil && len(names) > 0 {
		fmt.Println("PTR: " + strings.TrimSuffix(names[0], "."))
	}

	fmt.Println("ASN:")
	if len(info.Data.ASNs) == 0 {
		fmt.Println("   (not announced)")
	}
	for _, a := range info.Data.ASNs {
		fmt.Printf("   Num:  AS%d\n", a.ASN)
		fmt.Printf("   Name: %s\n", a.Holder)
	}

	fmt.Println("CIDR:")
	fmt.Printf("   Range: %s\n", info.Data.Resource)
	if info.Data.Block.Name != "" {
		fmt.Printf("   Desc:  %s\n", info.Data.Block.Name)
	}
	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	first := true
	for scanner.Scan() {
		ip := strings.TrimSpace(scanner.Text())
		if ip == "" {
			continue
		}
		if net.ParseIP(ip) == nil {
			fmt.Fprintf(os.Stderr, "invalid IP: %q\n", ip)
			continue
		}
		if !first {
			fmt.Println()
		}
		first = false

		if err := lookup(ip); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", ip, err)
		}
	}
}
