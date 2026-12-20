/*

=======================
Scilla - Information Gathering Tool
=======================

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see http://www.gnu.org/licenses/.

	@Repository:  https://github.com/edoardottt/scilla

	@Author:      edoardottt, https://edoardottt.com

	@License: https://github.com/edoardottt/scilla/blob/main/LICENSE

*/

package opendb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	httpUtils "github.com/edoardottt/scilla/internal/http"
)

const (
	certSpotterURL = "https://api.certspotter.com/v1/issuances"
	// The unauthenticated API is rate limited, so only the first pages are requested.
	certSpotterMaxPages = 3
)

// CertSpotterResult is the struct containing a CertSpotter issuance.
type CertSpotterResult struct {
	ID       string   `json:"id"`
	DNSNames []string `json:"dns_names"`
}

// CertSpotterSubdomains retrieves from the url below some known subdomains
// (taken from the certificate transparency logs).
func CertSpotterSubdomains(domain string, plain bool) []string {
	if !plain {
		fmt.Println("Pulling data from CertSpotter")
	}

	client := http.Client{
		Timeout: httpUtils.Seconds30,
	}

	output := make([]string, 0)
	after := ""

	for page := 0; page < certSpotterMaxPages; page++ {
		results, ok := certSpotterPage(&client, domain, after)
		if !ok || len(results) == 0 {
			break
		}

		for _, res := range results {
			for _, name := range res.DNSNames {
				// wildcard entries are not valid hostnames.
				if strings.HasPrefix(name, "*.") {
					continue
				}

				output = append(output, name)
			}
		}

		after = results[len(results)-1].ID
	}

	return output
}

// certSpotterPage requests a single page of issuances, starting after the given id.
func certSpotterPage(client *http.Client, domain, after string) ([]CertSpotterResult, bool) {
	query := url.Values{}
	query.Set("domain", domain)
	query.Set("include_subdomains", "true")
	query.Set("expand", "dns_names")

	if after != "" {
		query.Set("after", after)
	}

	resp, err := client.Get(certSpotterURL + "?" + query.Encode())
	if err != nil {
		return nil, false
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, false
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false
	}

	var results []CertSpotterResult
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, false
	}

	return results, true
}
