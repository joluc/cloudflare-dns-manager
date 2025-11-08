package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

const apiURL = "https://api.cloudflare.com/client/v4"

var (
	zone string
)

type Response struct {
	Result  json.RawMessage `json:"result"`
	Success bool            `json:"success"`
	Errors  []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type DNSRecord struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	TTL      int    `json:"ttl"`
	Proxied  bool   `json:"proxied"`
	Priority *int   `json:"priority,omitempty"`
}

type Client struct {
	token  string
	zone   string
	zoneID string
}

func (c *Client) request(method, path string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		bodyReader = bytes.NewBuffer(data)
	}

	req, _ := http.NewRequest(method, apiURL+path, bodyReader)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (c *Client) getZoneID() error {
	data, err := c.request("GET", "/zones?name="+c.zone, nil)
	if err != nil {
		return err
	}

	var resp Response
	json.Unmarshal(data, &resp)

	if !resp.Success {
		return fmt.Errorf("failed to get zone: %v", resp.Errors)
	}

	var zones []struct{ ID string }
	json.Unmarshal(resp.Result, &zones)

	if len(zones) == 0 {
		return fmt.Errorf("zone not found: %s", c.zone)
	}

	c.zoneID = zones[0].ID
	return nil
}

func (c *Client) list() error {
	if err := c.getZoneID(); err != nil {
		return err
	}

	data, err := c.request("GET", fmt.Sprintf("/zones/%s/dns_records", c.zoneID), nil)
	if err != nil {
		return err
	}

	var resp Response
	json.Unmarshal(data, &resp)

	var records []DNSRecord
	json.Unmarshal(resp.Result, &records)

	if len(records) == 0 {
		fmt.Println("No DNS records found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tTYPE\tNAME\tCONTENT\tPROXIED")
	for _, r := range records {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%v\n", r.ID, r.Type, r.Name, r.Content, r.Proxied)
	}
	w.Flush()
	return nil
}

func (c *Client) add(name, recordType, content string, priority *int) error {
	if err := c.getZoneID(); err != nil {
		return err
	}

	payload := map[string]interface{}{
		"type":    recordType,
		"name":    name,
		"content": content,
		"ttl":     1,
		"proxied": false,
	}

	if priority != nil {
		payload["priority"] = *priority
	}

	data, err := c.request("POST", fmt.Sprintf("/zones/%s/dns_records", c.zoneID), payload)
	if err != nil {
		return err
	}

	var resp Response
	json.Unmarshal(data, &resp)

	if !resp.Success {
		return fmt.Errorf("failed to add record: %v", resp.Errors)
	}

	var record DNSRecord
	json.Unmarshal(resp.Result, &record)
	if record.Priority != nil {
		fmt.Printf("✓ Added: %s %s → %s (Priority: %d, ID: %s)\n", record.Type, record.Name, record.Content, *record.Priority, record.ID)
	} else {
		fmt.Printf("✓ Added: %s %s → %s (ID: %s)\n", record.Type, record.Name, record.Content, record.ID)
	}
	return nil
}

func (c *Client) delete(recordID string) error {
	if err := c.getZoneID(); err != nil {
		return err
	}

	data, err := c.request("DELETE", fmt.Sprintf("/zones/%s/dns_records/%s", c.zoneID, recordID), nil)
	if err != nil {
		return err
	}

	var resp Response
	json.Unmarshal(data, &resp)

	if !resp.Success {
		return fmt.Errorf("failed to delete record: %v", resp.Errors)
	}

	fmt.Printf("✓ Deleted record: %s\n", recordID)
	return nil
}

func getClient() (*Client, error) {
	token := os.Getenv("CLOUDFLARE_API_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("CLOUDFLARE_API_TOKEN environment variable not set")
	}
	return &Client{token: token, zone: zone}, nil
}

var rootCmd = &cobra.Command{
	Use:   "cf-dns",
	Short: "Cloudflare DNS Manager",
	Long:  "A simple CLI tool to manage Cloudflare DNS records",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all DNS records for a zone",
	Example: `  cf-dns list --zone example.com`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}
		return client.list()
	},
}

var addCmd = &cobra.Command{
	Use:   "add <name> <type> <content> [priority]",
	Short: "Add a DNS record",
	Example: `  cf-dns add --zone example.com subdomain.example.com A 192.168.1.1
  cf-dns add --zone example.com www CNAME example.com
  cf-dns add --zone example.com example.com MX mail.example.com 10`,
	Args: cobra.RangeArgs(3, 4),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		name := args[0]
		recordType := args[1]
		content := args[2]

		var priority *int
		if len(args) == 4 {
			p, err := strconv.Atoi(args[3])
			if err != nil {
				return fmt.Errorf("invalid priority: %s", args[3])
			}
			priority = &p
		}

		return client.add(name, recordType, content, priority)
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete <record_id>",
	Short: "Delete a DNS record",
	Example: `  cf-dns delete --zone example.com abc123def456`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}
		return client.delete(args[0])
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&zone, "zone", "z", "", "DNS zone (required)")
	rootCmd.MarkPersistentFlagRequired("zone")

	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(deleteCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
