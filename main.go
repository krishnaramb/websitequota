package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	_ "github.com/mattn/go-sqlite3"
)

const (
	configPath   = "/usr/local/etc/websitequota.json"
	bonusPath    = "/usr/local/etc/bonus.json"
	lockdownPath = "/usr/local/etc/lockdown"
	dbPath       = "/var/lib/websitequota.db"
	hostsFile    = "/etc/hosts"
	blockBegin   = "# BEGIN websitequota"
	blockEnd     = "# END websitequota"
	apiPort      = "8787"
)

type Usage struct {
	Domain  string `json:"domain"`
	Seconds int    `json:"seconds"`
}

type StatItem struct {
	Domain string `json:"domain"`
	Used   int    `json:"used"`
	Quota  int    `json:"quota"`
}

var (
	baseQuotas  = map[string]int{}
	bonusQuotas = map[string]int{}
	quotaMu     sync.RWMutex
	currentDate string
	db          *sql.DB
)

func today() string { return time.Now().Format("2006-01-02") }

/* --- CLI COMMANDS (Client Mode) --- */

func cmdStatus() {
	resp, err := http.Get("http://127.0.0.1:" + apiPort + "/stats")
	if err != nil {
		fmt.Println("❌ Error: Daemon not responding. Is it running?")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var stats []StatItem
	if err := json.Unmarshal(body, &stats); err != nil {
		fmt.Println("❌ Error parsing stats:", err)
		return
	}

	fmt.Printf("\n📊 Website Usage Status (%s)\n", today())
	fmt.Printf("%-20s %-10s %-10s %-10s\n", "DOMAIN", "USED(m)", "QUOTA(m)", "LEFT(m)")
	fmt.Println(strings.Repeat("-", 55))
	for _, s := range stats {
		usedM := s.Used / 60
		quotaM := s.Quota / 60
		leftM := quotaM - usedM
		if leftM < 0 {
			leftM = 0
		}
		fmt.Printf("%-20s %-10d %-10d %-10d\n", s.Domain, usedM, quotaM, leftM)
	}
	fmt.Println()
}

/* --- Original Working Logic (Daemon Mode) --- */

func loadConfigs() {
	quotaMu.Lock()
	defer quotaMu.Unlock()

	if data, err := os.ReadFile(configPath); err == nil {
		json.Unmarshal(data, &baseQuotas)
	}

	if data, err := os.ReadFile(bonusPath); err == nil {
		var newBonus map[string]int
		if err := json.Unmarshal(data, &newBonus); err == nil {
			bonusQuotas = newBonus
		}
	} else {
		bonusQuotas = make(map[string]int)
	}
	log.Println("Internal configurations updated.")
}

func watchConfigs() {
	watcher, _ := fsnotify.NewWatcher()
	go func() {
		for {
			select {
			case event := <-watcher.Events:
				if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove) != 0 {
					loadConfigs()
					enforceBlockedSites()
				}
			case err := <-watcher.Errors:
				log.Println("Watcher error:", err)
			}
		}
	}()
	watcher.Add("/usr/local/etc/")
}

func rewriteHosts(blocked map[string]bool) {
	file, err := os.Open(hostsFile)
	if err != nil {
		return
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	skip := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, blockBegin) {
			skip = true
			continue
		}
		if strings.Contains(line, blockEnd) {
			skip = false
			continue
		}
		if !skip {
			lines = append(lines, line)
		}
	}

	lines = append(lines, blockBegin)
	for d := range blocked {
		lines = append(lines, "127.0.0.1 "+d, "127.0.0.1 www."+d)
	}
	lines = append(lines, blockEnd)
	_ = os.WriteFile(hostsFile, []byte(strings.Join(lines, "\n")+"\n"), 0644)
}

func enforceBlockedSites() {
	quotaMu.RLock()
	defer quotaMu.RUnlock()

	_, lockdownActive := os.Stat(lockdownPath)
	isPanicMode := lockdownActive == nil

	blocked := make(map[string]bool)

	for domain, baseLimit := range baseQuotas {
		var used int
		_ = db.QueryRow(`SELECT seconds FROM usage WHERE date=? AND domain=?`, today(), domain).Scan(&used)

		totalAllowed := baseLimit + bonusQuotas[domain]

		if isPanicMode || (totalAllowed > 0 && used >= totalAllowed) {
			blocked[domain] = true
			if domain == "roblox.com" {
				_ = exec.Command("pkill", "-9", "-x", "RobloxPlayer").Run()
			}
		}
	}
	rewriteHosts(blocked)
}

func midnightWatcher() {
	currentDate = today()
	for {
		time.Sleep(1 * time.Minute)
		if today() != currentDate {
			log.Println("Midnight detected. Resetting limits.")
			currentDate = today()
			os.Remove(bonusPath)
			os.Remove(lockdownPath)
			loadConfigs()
			rewriteHosts(map[string]bool{})
		}
	}
}

func startAppMonitor() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		if err := exec.Command("pgrep", "-x", "RobloxPlayer").Run(); err == nil {
			db.Exec(`INSERT INTO usage (date, domain, seconds) VALUES (?, ?, ?) 
				ON CONFLICT(date, domain) DO UPDATE SET seconds = seconds + ?`,
				today(), "roblox.com", 30, 30)
			enforceBlockedSites()
		}
	}
}

/* --- Main Logic --- */

func main() {
	// 1. Check for CLI arguments FIRST to prevent port conflicts
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "status":
			cmdStatus()
			return
		case "reload":
			// Simple trigger for watchConfigs by touching the config
			exec.Command("touch", configPath).Run()
			fmt.Println("✅ Reload signal sent to daemon.")
			return
		default:
			fmt.Println("Usage: websitequota [status|reload]")
			return
		}
	}

	// 2. Start Daemon Mode (No arguments provided)
	os.MkdirAll("/var/lib", 0755)
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS usage (
		date TEXT, domain TEXT, seconds INTEGER, PRIMARY KEY (date, domain)
	)`)

	loadConfigs()
	watchConfigs()
	go midnightWatcher()
	go startAppMonitor()
	enforceBlockedSites()

	http.HandleFunc("/usage", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			return
		}

		var u Usage
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			return
		}

		db.Exec(`INSERT INTO usage (date, domain, seconds) VALUES (?, ?, ?) 
			ON CONFLICT(date, domain) DO UPDATE SET seconds = seconds + ?`,
			today(), u.Domain, u.Seconds, u.Seconds)

		enforceBlockedSites()

		var totalUsed int
		_ = db.QueryRow(`SELECT seconds FROM usage WHERE date=? AND domain=?`, today(), u.Domain).Scan(&totalUsed)

		quotaMu.RLock()
		_, panic := os.Stat(lockdownPath)
		limit := baseQuotas[u.Domain] + bonusQuotas[u.Domain]
		quotaMu.RUnlock()

		isBlocked := (panic == nil) || (limit > 0 && totalUsed >= limit)
		json.NewEncoder(w).Encode(map[string]interface{}{"blocked": isBlocked})
	})

	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		quotaMu.RLock()
		defer quotaMu.RUnlock()

		var stats []StatItem
		for domain, base := range baseQuotas {
			var used int
			_ = db.QueryRow(`SELECT seconds FROM usage WHERE date=? AND domain=?`, today(), domain).Scan(&used)
			stats = append(stats, StatItem{
				Domain: domain,
				Used:   used,
				Quota:  base + bonusQuotas[domain],
			})
		}
		json.NewEncoder(w).Encode(stats)
	})

	log.Printf("WebsiteQuota Daemon active on 127.0.0.1:%s", apiPort)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+apiPort, nil))
}
