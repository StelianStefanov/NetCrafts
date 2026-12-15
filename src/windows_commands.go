package src

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"strings"
)

func GetSubnetIPWindows() string {
	cmd := exec.Command("powershell", "-NoProfile", "-Command", `Get-NetIPAddress -AddressFamily IPv4 | Where-Object { $_.PrefixOrigin -ne 'WellKnown' -and $_.IPAddress -notlike '169.254.*' } | ForEach-Object { "$($_.IPAddress)/$($_.PrefixLength)" }`)
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Printf("Unable to get subnet IP: %v\n%s\n", err, strings.TrimSpace(string(output)))
		return ""
	}

	ips := strings.Fields(string(output))
	if len(ips) == 0 {
		return ""
	}

	return ips[len(ips)-1]
}

func NmapWindows() map[int]Device {
	subnet := GetSubnetIPWindows()
	if subnet == "" {
		log.Print("No Subnet found")
		return nil
	}
	fmt.Println("SUBNET:", subnet)

	forEachObject := `ForEach-Object { if ($_ -match 'Nmap scan report for (?:(.+) \()?([\d\.]+)\)?') { $h = if ($matches[1]) { $matches[1] } else { 'N/A' }; $ip = $matches[2] } elseif ($_ -match 'MAC Address: ([0-9A-F:]+) \((.+)\)') { "$ip $($matches[1]) $(if ($h -eq 'N/A') { $matches[2] } else { $h })" } }`

	cmd := exec.Command(
		"powershell",
		"-NoProfile",
		"-Command",
		fmt.Sprintf("nmap -sn -v %s | %s", subnet, forEachObject),
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		log.Printf("Nmap scan failed: %v\n%s\n%s", err, stdout.String(), stderr.String())
		return nil
	}

	trimmed := strings.TrimSpace(stdout.String())
	if trimmed == "" {
		return nil
	}

	devices := strings.Split(trimmed, "\n")

	outputMap := FormatNmapResult(devices)
	SaveToJson(outputMap)

	return outputMap
}

func GetDNSWindows() string {
	cmd := exec.Command(
		"powershell",
		"-NoProfile",
		"-Command",
		"(Get-DnsClientServerAddress -AddressFamily IPv4).ServerAddresses | Select-Object -Unique",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Unable to find DNS: %v\n%s\n", err, strings.TrimSpace(string(output)))
		return ""
	}

	ips := strings.Fields(string(output))
	if len(ips) == 0 {
		return ""
	}

	return ips[len(ips)-1]
}

func GetDHCPWindows() string {
	cmd := exec.Command(
		"powershell",
		"-NoProfile",
		"-Command",
		"(Get-CimInstance Win32_NetworkAdapterConfiguration -Filter 'DHCPEnabled = True').DHCPServer",
	)

	output, err := cmd.CombinedOutput()
	if strings.TrimSpace(string(output)) == "" {
		return "No DHCP found. Most likely using a static IP allocation"

	}

	if err != nil {
		fmt.Printf("Unable to get DNS: %v\n%s\n", err, strings.TrimSpace(string(output)))
	}

	return strings.TrimSpace(string(output))
}
