package cmd_setup_dns

// hoopoo:summary=Configure the system DNS provider.
// hoopoo:args=[Cloudflare|Google|DHCP|Custom]
// hoopoo:requires-sudo=true

import (
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "strings"
)

const (
  resolvedConf = "/etc/systemd/resolved.conf"
  networkDir   = "/etc/systemd/network"
)

func lockDNSToResolved() error {
  pattern := filepath.Join(networkDir, "*.network")
  files, err := filepath.Glob(pattern)
  if err != nil {
    return fmt.Errorf("failed to list network files: %w", err)
  }

  for _, file := range files {
    data, err := os.ReadFile(file)
    if err != nil {
      continue
    }

    content := string(data)
    if !strings.Contains(content, "[DHCPv4]") {
      continue
    }

    // Check if UseDNS is already set under [DHCPv4]
    dhcpSection := extractSection(content, "[DHCPv4]")
    if !strings.Contains(dhcpSection, "UseDNS=") {
      // Add UseDNS=no after [DHCPv4]
      cmd := exec.Command("sudo", "sed", "-i", "/^\\[DHCPv4\\]/a UseDNS=no", file)
      if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to add UseDNS to DHCPv4 in %s: %w", file, err)
      }
    }

    // Check if IPv6AcceptRA section exists and add UseDNS if missing
    if strings.Contains(content, "[IPv6AcceptRA]") {
      ipv6Section := extractSection(content, "[IPv6AcceptRA]")
      if !strings.Contains(ipv6Section, "UseDNS=") {
        cmd := exec.Command("sudo", "sed", "-i", "/^\\[IPv6AcceptRA\\]/a UseDNS=no", file)
        if err := cmd.Run(); err != nil {
          return fmt.Errorf("failed to add UseDNS to IPv6AcceptRA in %s: %w", file, err)
        }
      }
    }
  }

  return nil
}

func unlockDNSToDHCP() error {
  pattern := filepath.Join(networkDir, "*.network")
  files, err := filepath.Glob(pattern)
  if err != nil {
    return fmt.Errorf("failed to list network files: %w", err)
  }

  for _, file := range files {
    // Remove UseDNS=no after [DHCPv4]
    cmd := exec.Command("sudo", "sed", "-i", "/^\\[DHCPv4\\]/{n;/^UseDNS=no$/d}", file)
    if err := cmd.Run(); err != nil {
      return fmt.Errorf("failed to remove UseDNS from DHCPv4 in %s: %w", file, err)
    }

    // Remove UseDNS=no after [IPv6AcceptRA]
    cmd = exec.Command("sudo", "sed", "-i", "/^\\[IPv6AcceptRA\\]/{n;/^UseDNS=no$/d}", file)
    if err := cmd.Run(); err != nil {
      return fmt.Errorf("failed to remove UseDNS from IPv6AcceptRA in %s: %w", file, err)
    }
  }

  return nil
}

func extractSection(content, sectionHeader string) string {
  lines := strings.Split(content, "\n")
  var section strings.Builder
  inSection := false

  for _, line := range lines {
    trimmed := strings.TrimSpace(line)
    if trimmed == sectionHeader {
      inSection = true
      continue
    }
    if inSection {
      if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
        break
      }
      section.WriteString(line + "\n")
    }
  }

  return section.String()
}

func writeResolvedConf(config string) error {
  cmd := exec.Command("sudo", "tee", resolvedConf)
  cmd.Stdin = strings.NewReader(config)
  cmd.Stdout = nil
  cmd.Stderr = os.Stderr
  return cmd.Run()
}

func restartServices() error {
  cmd := exec.Command("sudo", "systemctl", "restart", "systemd-networkd", "systemd-resolved")
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  return cmd.Run()
}

func Run(argv []string) {
  var dns string

  if (len(argv)+1) > 1 {
    dns = argv[0]
  } else {
    cmd := exec.Command("gum", "choose", "--height", "6", "--header", "Select DNS provider", "Cloudflare", "Google", "DHCP", "Custom")
    cmd.Stdin = os.Stdin
    cmd.Stderr = os.Stderr
    output, err := cmd.Output()
    if err != nil {
      os.Exit(0)
    }
    dns = strings.TrimSpace(string(output))
  }

  switch dns {
  case "Cloudflare":
    config := `[Resolve]
DNS=1.1.1.1#cloudflare-dns.com 1.0.0.1#cloudflare-dns.com 2606:4700:4700::1111#cloudflare-dns.com 2606:4700:4700::1001#cloudflare-dns.com
FallbackDNS=9.9.9.9#dns.quad9.net 149.112.112.112#dns.quad9.net 2620:fe::fe#dns.quad9.net 2620:fe::9#dns.quad9.net
DNSOverTLS=opportunistic
`
    if err := writeResolvedConf(config); err != nil {
      fmt.Fprintf(os.Stderr, "error writing resolved.conf: %v\n", err)
      os.Exit(1)
    }
    if err := lockDNSToResolved(); err != nil {
      fmt.Fprintf(os.Stderr, "error locking DNS: %v\n", err)
      os.Exit(1)
    }

  case "Google":
    config := `[Resolve]
DNS=8.8.8.8#dns.google 8.8.4.4#dns.google 2001:4860:4860::8888#dns.google 2001:4860:4860::8844#dns.google
FallbackDNS=9.9.9.9#dns.quad9.net 149.112.112.112#dns.quad9.net 2620:fe::fe#dns.quad9.net 2620:fe::9#dns.quad9.net
DNSOverTLS=opportunistic
`
    if err := writeResolvedConf(config); err != nil {
      fmt.Fprintf(os.Stderr, "error writing resolved.conf: %v\n", err)
      os.Exit(1)
    }
    if err := lockDNSToResolved(); err != nil {
      fmt.Fprintf(os.Stderr, "error locking DNS: %v\n", err)
      os.Exit(1)
    }

  case "DHCP":
    config := `[Resolve]
DNSOverTLS=no
`
    if err := writeResolvedConf(config); err != nil {
      fmt.Fprintf(os.Stderr, "error writing resolved.conf: %v\n", err)
      os.Exit(1)
    }
    if err := unlockDNSToDHCP(); err != nil {
      fmt.Fprintf(os.Stderr, "error unlocking DNS: %v\n", err)
      os.Exit(1)
    }

  case "Custom":
    fmt.Println("Enter your DNS servers (space-separated, e.g. '192.168.1.1 1.1.1.1'):")
    var dnsServers string
    if _, err := fmt.Scanln(&dnsServers); err != nil || dnsServers == "" {
      fmt.Fprintln(os.Stderr, "error: no DNS servers provided")
      os.Exit(1)
    }

    config := fmt.Sprintf(`[Resolve]
DNS=%s
FallbackDNS=9.9.9.9#dns.quad9.net 149.112.112.112#dns.quad9.net 2620:fe::fe#dns.quad9.net 2620:fe::9#dns.quad9.net
`, dnsServers)
    if err := writeResolvedConf(config); err != nil {
      fmt.Fprintf(os.Stderr, "error writing resolved.conf: %v\n", err)
      os.Exit(1)
    }
    if err := lockDNSToResolved(); err != nil {
      fmt.Fprintf(os.Stderr, "error locking DNS: %v\n", err)
      os.Exit(1)
    }

  default:
    fmt.Fprintf(os.Stderr, "error: invalid DNS provider '%s'\n", dns)
    os.Exit(1)
  }

  if err := restartServices(); err != nil {
    fmt.Fprintf(os.Stderr, "error restarting services: %v\n", err)
    os.Exit(1)
  }

  fmt.Printf("DNS configured to %s\n", dns)
}
