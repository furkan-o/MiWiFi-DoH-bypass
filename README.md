# Xiaomi AX3000T Embedded DoH Proxy

This project is a lightweight, zero-dependency DNS-over-HTTPS (DoH) proxy written in Go, specifically optimized and cross-compiled to run directly inside the stock firmware of the **Xiaomi AX3000T** router (MediaTek Filogic 820 / `aarch64` architecture).

It bypasses local ISP DNS manipulation, transparently routing all network-wide DNS queries securely via Cloudflare DoH (`1.1.1.1`), maintaining full support for modern security extensions like **ECH (Encrypted Client Hello)**.

## Features

- **Hardware Tailored:** Built specifically for `aarch64` Linux kernels running inside embedded environments.
- **RAM Optimized:** Fine-tuned runtime using aggressive Garbage Collection targets (`GOGC=20`) to maintain a minimal memory footprint (under ~10-15MB RAM), preventing the router's OOM killer from terminating the process.
- **Connection Pooling:** Utilizes a structured `http.Client` with explicit timeouts and connection recycling to avoid raw TCP/TLS handshake overhead on every query.
- **Resilient Integration:** Integrates into Xiaomi's native `procd` init system for automatic respawning upon failure and cold-boot activation.
```
root@XiaoQiang:~# cat /proc/23598/status | grep -E 'VmRSS'
VmRSS:      9972 kB
```
---

## Technical Architecture

[ Client Device ]
│ (Port 53 - Plain DNS)

▼

[ Xiaomi dnsmasq ] ──(Forwards local loops via 8.8.8.8)──► [ Break WAN Loop ]
│ (Forwards network queries to Port 5353)

▼

[ Go DoH Proxy (127.0.0.1:5353) ]
│ (HTTPS POST - Port 443 Encrypted Raw Payload)

▼

[ Cloudflare Upstream (1.1.1.1/dns-query) ]


---

## Deployment & Compilation

### 1. Cross-Compilation

Since the Xiaomi AX3000T runs an ARM64 dual-core processor, cross-compile the Go application from your host machine with stripped debugging symbols to dramatically minimize binary size:


# On Linux/macOS
```
env GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o dohproxy main.go
```
# On Windows PowerShell
```
$env:GOOS="linux"; $env:GOARCH="arm64"; go build -ldflags="-s -w" -o dohproxy main.go
```
2. Transfer to Router
Deploy the binary to the router's non-volatile storage partition (/data) so it persists across reboots:


```scp dohproxy root@192.168.31.1:/data/```
Connect via SSH and grant execution rights:


```chmod +x /data/dohproxy```

#### Configuration
1. Router WAN DNS & Loop Fix
To prevent standard TLS/NTP bootstrap deadlocks, isolate system DNS tasks by updating the local dnsmasq include directory:


```echo -e "no-resolv\nserver=/1.1.1.1/8.8.8.8\nserver=127.0.0.1#5353" > /etc/dnsmasq.d/doh_proxy.conf```
Restart the DNS dispatcher:


```killall dnsmasq
/etc/init.d/dnsmasq start
```
### 2. Native System Automation
Create a startup service inside the procd manager to automate execution and enable watchdogs:


```vi /etc/init.d/dohproxy```
Paste the following service definition:

```
#!/bin/sh /etc/rc.common

START=15
STOP=85
USE_PROCD=1
PROG=/data/dohproxy

start_service() {
    if [ -x "$PROG" ]; then
        procd_open_instance "dohproxy"
        procd_set_param command "$PROG"
        procd_set_param env GOGC=20
        procd_set_param respawn ${respawn_threshold:-3600} ${respawn_timeout:-5} ${respawn_retry:-5}
        procd_set_param stdout 0
        procd_set_param stderr 0
        procd_close_instance
    fi
}

stop_service() {
    killall dohproxy
}
```
Register and arm the boot sequence:


```chmod +x /etc/init.d/dohproxy
/etc/init.d/dohproxy enable
/etc/init.d/dohproxy start
```
## Verification
To confirm the cryptographic pipe is active across your network, restart the hardware (reboot), connect any client device to the wireless pool, and visit:

👉 https://1.1.1.1/help

Verify that Using DNS over HTTPS (DoH) returns Yes.

## License
MIT License. Feel free to fork and customize for other embedded OpenWrt/MIPS architectures.
