//go:build !darwin

package implant

import "fmt"

// Stubs for macOS-only post-exploitation modules; the dispatcher reports
// a clean error instead of breaking cross-compilation.

func runJXA(string) (string, error)         { return "", fmt.Errorf("jxa: darwin only") }
func runOSA(string) (string, error)         { return "", fmt.Errorf("osa: darwin only") }
func askpass(string) (string, error)        { return "", fmt.Errorf("askpass: darwin only") }
func tccEnumerate() (string, error)         { return "", fmt.Errorf("tcc: darwin only") }
func keychainInventory() (string, error)    { return "", fmt.Errorf("keychain: darwin only") }
func keychainFind(string) (string, error)   { return "", fmt.Errorf("keychain_find: darwin only") }
func clipboardRead() (string, error)        { return "", fmt.Errorf("clipboard: darwin only") }
func clipboardWatch(int) (string, error)    { return "", fmt.Errorf("clipboard_watch: darwin only") }
func persistShellRC(string) (string, error) { return "", fmt.Errorf("persist_shellrc: darwin only") }

func privesc() (string, error)               { return "", fmt.Errorf("privesc: darwin only") }
func wifiList() (string, error)              { return "", fmt.Errorf("wifi: darwin only") }
func browserHistory(string) (string, error)  { return "", fmt.Errorf("browser_history: darwin only") }
func spotlightSearch(string) (string, error) { return "", fmt.Errorf("spotlight: darwin only") }
func psNet() (string, error)                 { return "", fmt.Errorf("ps_net: darwin only") }
func persistList() (string, error)           { return "", fmt.Errorf("persist_list: darwin only") }
func hostsweep(string) (string, error)       { return "", fmt.Errorf("hostsweep: darwin only") }

func wifiPasswords() (string, error) { return "", fmt.Errorf("wifi passwords: darwin only") }
