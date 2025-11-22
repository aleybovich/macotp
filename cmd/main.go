package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"macotp/internal/accessibility"
	"macotp/internal/auth"
	"macotp/internal/hotkey"
	"macotp/internal/keychain"
	"macotp/internal/totp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/atotto/clipboard"
)

const (
	serviceName = "macOTP"
	accountName = "seed"
)

//go:embed com.macotp.daemon.plist
var plistTemplate string

func main() {
	daemonMode := flag.Bool("daemon", false, "Run in background daemon mode")
	install := flag.Bool("install", false, "Install as daemon and set up to start on login")
	uninstall := flag.Bool("uninstall", false, "Uninstall daemon and remove from login")
	flag.Parse()

	// Handle install
	if *install {
		if err := installDaemon(); err != nil {
			fmt.Fprintf(os.Stderr, "Install failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Installed! macOTP will start on login.")
		fmt.Println("   Press Cmd+Ctrl+P to show window")
		fmt.Println("   Press Cmd+Ctrl+O to auto-type OTP")
		return
	}

	// Handle uninstall
	if *uninstall {
		if err := uninstallDaemon(); err != nil {
			fmt.Fprintf(os.Stderr, "Uninstall failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Uninstalled!")
		return
	}

	fmt.Println("Starting macOTP app")
	a := app.New()
	w := a.NewWindow("macOTP")

	var currentSeed string

	// Menu
	settingsMenu := fyne.NewMenu("Settings",
		fyne.NewMenuItem("Reset Seed", func() {
			dialog.ShowConfirm("Reset Seed", "Are you sure you want to change the seed?", func(confirmed bool) {
				if confirmed {
					go func() {
						if !auth.Authenticate("Authenticate to reset OTP seed") {
							fyne.Do(func() {
								dialog.ShowError(fmt.Errorf("authentication failed"), w)
							})
							return
						}

						newSeed := promptForSeed(a, w)
						if newSeed != "" {
							keychain.DeleteSeed()
							keychain.StoreSeed(newSeed)
							currentSeed = newSeed
							fyne.Do(func() {
								dialog.ShowInformation("Success", "Seed updated successfully!", w)
							})
						}
					}()
				}
			}, w)
		}),
	)
	w.SetMainMenu(fyne.NewMainMenu(settingsMenu))

	// Placeholder UI
	copyButton := widget.NewButton("Copy OTP (Loading...)", func() {})

	w.SetContent(container.NewPadded(
		copyButton,
	))
	w.Resize(fyne.NewSize(200, 200))

	var timerRunning bool
	var stopTimer chan bool

	// Function to load seed and start UI (called on window show)
	initializeApp := func() {
		go func() {
			time.Sleep(100 * time.Millisecond) // Brief delay for UI to stabilize

			// Authenticate every time window is shown
			fmt.Println("Authenticating on window show")
			if !authenticate(a, w) {
				fmt.Println("Auth failed")
				fyne.Do(func() {
					dialog.ShowError(fmt.Errorf("authentication failed"), w)
					if *daemonMode {
						w.Hide()
					} else {
						a.Quit()
					}
				})
				return
			}
			fmt.Println("Auth successful")

			// Load seed from keychain every time
			fmt.Println("Loading seed from keychain")
			seed, err := keychain.GetSeed()
			if err != nil {
				fmt.Println("No seed found, prompting")
				seed = promptForSeed(a, w)
				if seed == "" {
					fmt.Println("No seed provided")
					if *daemonMode {
						fyne.Do(func() { w.Hide() })
					} else {
						log.Fatal("No seed provided")
					}
					return
				}
				keychain.StoreSeed(seed)
				fmt.Println("Seed stored")
			} else {
				fmt.Println("Seed found")
			}

			fmt.Println("Updating UI")
			currentSeed = seed
			fmt.Printf("Current seed loaded\n")
			// Update UI
			fyne.Do(func() {
				copyButton.OnTapped = func() {
					fmt.Println("Copy button clicked")
					otp, err := totp.GenerateOTP(currentSeed)
					if err != nil {
						fmt.Printf("Error generating OTP: %v\n", err)
						return
					}
					fmt.Println("Generated OTP")
					err = clipboard.WriteAll(otp)
					if err != nil {
						fmt.Printf("Error copying to clipboard: %v\n", err)
						return
					}
					fmt.Println("OTP copied, clearing seed from memory")
					// Clear seed from memory for security
					currentSeed = ""
					fmt.Println("Seed cleared from memory")

					if *daemonMode {
						fmt.Println("Hiding window (daemon mode)")
						w.Hide()
					} else {
						fmt.Println("Quitting app")
						a.Quit()
					}
				}
			})

			fmt.Println("Starting timer")
			// Timer - update button text with remaining time
			if !timerRunning {
				timerRunning = true
				stopTimer = make(chan bool)
				go func() {
					for {
						select {
						case <-stopTimer:
							return
						default:
							remaining := totp.GetRemainingTime()
							fyne.Do(func() {
								copyButton.SetText(fmt.Sprintf("Copy OTP (%d sec)", remaining))
							})
							time.Sleep(1 * time.Second)
						}
					}
				}()
			}
			fmt.Println("Timer started")
		}()
	}

	// Headless auto-type function (no UI)
	autoTypeOTP := func() {
		fmt.Println("Auto-type hotkey triggered (Cmd+Ctrl+O)")
		go func() {
			// Authenticate without showing window
			fmt.Println("Authenticating for auto-type")
			if !authenticate(a, w) {
				fmt.Println("Auth failed for auto-type")
				return
			}
			fmt.Println("Auth successful for auto-type")

			// Load seed from keychain
			fmt.Println("Loading seed for auto-type")
			seed, err := keychain.GetSeed()
			if err != nil {
				fmt.Println("No seed found for auto-type")
				return
			}

			// Generate OTP
			otp, err := totp.GenerateOTP(seed)
			if err != nil {
				fmt.Printf("Error generating OTP for auto-type: %v\n", err)
				return
			}
			fmt.Println("OTP generated for auto-type")

			// Check and request accessibility permission
			if !accessibility.IsEnabled() {
				fmt.Println("⚠️  Accessibility permission required!")
				fmt.Println("   Requesting permission...")
				accessibility.Request()
				fmt.Println("   Please grant permission in System Settings and try again")
				return
			}

			// Auto-type using AppleScript
			cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "System Events" to keystroke "%s"`, otp))
			err = cmd.Run()
			if err != nil {
				fmt.Printf("Error auto-typing OTP: %v\n", err)
				return
			}
			fmt.Println("OTP auto-typed successfully")
		}()
	}

	// Register global hotkeys
	// Cmd+Ctrl+P - Show window
	// Cmd+Ctrl+O - Auto-type (headless)
	hotkey.Register(func() {
		fmt.Println("Show window hotkey triggered (Cmd+Ctrl+P)")
		fyne.Do(func() {
			if w.Canvas() != nil {
				// Show and focus window, then initialize
				w.Show()
				w.RequestFocus()
				initializeApp()
			}
		})
	}, autoTypeOTP)

	// Initialize after app starts (only in non-daemon mode)
	if !*daemonMode {
		a.Lifecycle().SetOnStarted(func() {
			fmt.Println("App started in normal mode, initializing")
			initializeApp()
		})
	}

	// Cleanup function when window is hidden
	cleanupSeed := func() {
		fmt.Println("Window hidden, clearing seed from memory")
		currentSeed = ""
	}

	if *daemonMode {
		// Daemon mode: don't show window on startup
		fmt.Println("Running in daemon mode - use Cmd+Ctrl+P to show window")
		w.SetCloseIntercept(func() {
			// Instead of closing, hide the window and clear seed
			cleanupSeed()
			w.Hide()
		})
		a.Run()
	} else {
		// Normal mode: show window and close on exit
		w.SetCloseIntercept(func() {
			cleanupSeed()
			a.Quit()
		})
		w.ShowAndRun()
	}
}

func promptForSeed(a fyne.App, w fyne.Window) string {
	seedChan := make(chan string, 1)
	fyne.Do(func() {
		entry := widget.NewEntry()
		entry.SetPlaceHolder("Enter OTP seed (base32)")

		content := container.NewVBox(
			widget.NewLabel("Enter your TOTP seed (base32 encoded):"),
			entry,
			widget.NewLabel("Example: JBSWY3DPEHPK3PXP"),
			widget.NewLabel("Must be valid base32 (A-Z, 2-7)"),
		)

		d := dialog.NewCustomConfirm("Setup OTP Seed", "Save", "Cancel", content, func(ok bool) {
			if ok {
				seed := entry.Text
				// Validate by trying to generate OTP
				_, err := totp.GenerateOTP(seed)
				if err != nil {
					fyne.Do(func() {
						dialog.ShowError(fmt.Errorf("invalid seed: %v", err), w)
					})
					seedChan <- ""
				} else {
					seedChan <- seed
				}
			} else {
				seedChan <- ""
			}
		}, w)
		d.Resize(fyne.NewSize(400, 200))
		d.Show()
	})
	return <-seedChan
}

func authenticate(a fyne.App, w fyne.Window) bool {
	return auth.Authenticate("macOTP needs to access your OTP seed")
}

func installDaemon() error {
	// Get current executable path
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Resolve symlinks
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return fmt.Errorf("failed to resolve symlinks: %w", err)
	}

	// Install directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	installDir := filepath.Join(homeDir, ".local", "bin")
	installPath := filepath.Join(installDir, "macotp")

	// Create install directory
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("failed to create install directory: %w", err)
	}

	// Copy binary to install location
	fmt.Println("Copying binary to", installPath)
	if err := exec.Command("cp", exePath, installPath).Run(); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}

	// Code sign the binary (force re-sign if already signed)
	fmt.Println("Code signing binary...")
	if err := exec.Command("codesign", "-f", "-s", "-", installPath).Run(); err != nil {
		// Ignore signing errors, not critical
		fmt.Println("Warning: code signing failed (not critical):", err)
	}

	// Create plist with correct path
	plistContent := strings.Replace(plistTemplate, "{{BINARY_PATH}}", installPath, 1)

	// Write plist to LaunchAgents
	launchAgentsDir := filepath.Join(homeDir, "Library", "LaunchAgents")
	if err := os.MkdirAll(launchAgentsDir, 0755); err != nil {
		return fmt.Errorf("failed to create LaunchAgents directory: %w", err)
	}

	plistPath := filepath.Join(launchAgentsDir, "com.macotp.daemon.plist")
	fmt.Println("Installing launch agent to", plistPath)
	if err := os.WriteFile(plistPath, []byte(plistContent), 0644); err != nil {
		return fmt.Errorf("failed to write plist: %w", err)
	}

	// Load launch agent
	fmt.Println("Loading launch agent...")
	if err := exec.Command("launchctl", "load", plistPath).Run(); err != nil {
		return fmt.Errorf("failed to load launch agent: %w", err)
	}

	return nil
}

func uninstallDaemon() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	// Unload launch agent
	plistPath := filepath.Join(homeDir, "Library", "LaunchAgents", "com.macotp.daemon.plist")
	fmt.Println("Unloading launch agent...")
	exec.Command("launchctl", "unload", plistPath).Run() // Ignore error if not loaded

	// Remove plist
	fmt.Println("Removing launch agent...")
	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove plist: %w", err)
	}

	// Remove binary
	installPath := filepath.Join(homeDir, ".local", "bin", "macotp")
	fmt.Println("Removing binary from", installPath)
	if err := os.Remove(installPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove binary: %w", err)
	}

	return nil
}
