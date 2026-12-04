package main

import (
	// "bytes"
	"context"
	"fmt"
	"os"
	// "os/exec"
	"time"
	"encoding/base64"
	"strconv"
	"github.com/rudyjcruz831/interface-ai/model"
)

// Practice runner: these functions print actions; they do not control a real UI.
// Exercise: add the missing "read" branch in the switch below.

// Step describes one instruction in a saved workflow.
type Step struct {
	Action string
	Target string
	Value  string
}

func main() {

		goal := `Login user. and get user account balance.`

		previousResult := "No action has been attempted yet."

		// TODO: Replace these hardcoded credentials with a secure method of obtaining user input.
		// or from a secure storage mechanism.
		userCredentials := map[string]string{
			"username": "juanalvarez",
			"password": "A8xjePXY7BV@@",
		}

		inputName := []string{}
		
		// Collect the names of the inputs from the userCredentials map.
		for name := range userCredentials {
			inputName = append(inputName, name)
		}

		// Set a timeout for the entire workflow to prevent it from running indefinitely.
		const workflowTimeout = 60 * time.Second

		// Create a context with a timeout for the workflow.
		ctx, cancel := context.WithTimeout(
			context.Background(),
			workflowTimeout,
		)
		defer cancel()

		// Initialize the browser and ensure it is closed when done.
		browser := model.NewBrowser(ctx)
		// Ensure the browser is closed when the function exits, even if an error occurs.
		defer browser.Close()

		// Initialize the AI with the input names.
		ai, err := model.NewAI(inputName)
		if err != nil {
			fmt.Println("Error initializing AI:", err)
			return
		}

		// Navigate to the target URL and check for errors.
		errNav := browser.Navigate("https://parabank.parasoft.com/parabank/index.htm")
	 	if errNav != nil {
			fmt.Println("Error navigating to URL:", errNav)
			return
		}

		// Capture the initial screenshot of the webpage.
		imageBytes, err := browser.Screenshot()
		if err != nil {
			fmt.Println("Error capturing screenshot:", err)
			return
		}

		// Save the initial screenshot to a file for debugging purposes.
	workflowloop:
		for i := 0; i < 10; i++ {
			// Stop even if the previous iteration performed no browser action.
			if err := ctx.Err(); err != nil {
				fmt.Println("Workflow stopped:", err)
				break workflowloop
			}

			// encodeToBase64 is a helper function to encode bytes to base64f.
			encodeToBase64 := func(b []byte) string {
				return base64.StdEncoding.EncodeToString(b)
			}

			// Convert the screenshot to a base64-encoded string for the AI to process.
			imageURL := "data:image/png;base64," + encodeToBase64(imageBytes)

			// Get the AI's recommended actions based on the current screenshot, goal, and previous result.
			result, err := ai.GetActions(ctx, imageURL, goal, previousResult)
			if err != nil {
				fmt.Println("Error getting AI response:", err)
				break workflowloop
			}

			// Check if the AI returned any actions. If not, print the model's message and exit the loop.
			if len(result.Actions) == 0 {
				fmt.Println("No action returned")

				if result.Text != "" {
					fmt.Println("Model message:", result.Text)
					break workflowloop
				}
				break workflowloop
			}

			// Print the AI's response text for debugging purposes.	
			fmt.Println("AI action length:", len(result.Actions))
			// Process the first action returned by the AI.
			action := result.Actions[0]

			fmt.Println("AI text: ", result.Text)
			switch action.FunctionName {
			case "click":
				// Extract the target and coordinates from the action's arguments.
				target, targetOk := action.Arguments["target"].(string)
				// what is xOk and yOk? They are type assertions to check if the values in the 
				// action.Arguments map can be asserted to float64. If they can, xOk and yOk will be true; otherwise, they will be false.
				x, xOk := action.Arguments["x"].(float64)
				y, yOk := action.Arguments["y"].(float64)

				if !targetOk || !xOk || !yOk {
					fmt.Println("Invalid click arguments : expected target, x, and y")
					break workflowloop
				}

				if target == "" {
					fmt.Println("Click target is empty")
					break workflowloop
				}

				if x < 0 || x >= 1920 || y < 0 || y >= 1080 {
					fmt.Println("Click coordinates are outside the viewport.")
					break workflowloop
				}

				err := browser.Click(target, x, y)
				if err != nil {
					previousResult = fmt.Sprintf(" Click on %q reported an error %v. The UI outcome is unverified.",
						target, err)
					fmt.Println(previousResult)
					break workflowloop
				}

				previousResult = fmt.Sprintf("CLicked coordinates (%g, %g), intending to click %q. "+
					"The browser command returned no error. "+
					"Check the current screeenshot for the result.", x, y, target)

				imageBytes, err = browser.Screenshot()
				if err != nil {
					fmt.Println("Error capturing screenshot after click:", err)
					break workflowloop
				}
				errWrite := os.WriteFile("images/after-click-"+strconv.Itoa(i)+".png", imageBytes, 0600)
				if errWrite != nil {
					fmt.Println("Error saving screenshot after click:", errWrite)
					break workflowloop
				}
				fmt.Println("Saved after-click.png", i)

			case "type":
				target, targetOk := action.Arguments["target"].(string)
				// value, valueOK := typeAction.Arguments["value"].(string)

				if !targetOk {
					fmt.Println("Invalid type arguments: expected target and input")
					break workflowloop
				}

				err := browser.TypeText(target, userCredentials)
				if err != nil {
					// fmt.Println("Error performing type action:", err)
					previousResult = fmt.Sprintf("Type text into %q reported an error %v. The UI outcome is unverified.",
						target, err)
					fmt.Println(previousResult)
					break workflowloop
				}

				previousResult = fmt.Sprintf(
					"Ran the typing command in the currently focused field. "+
						"The intended field was %q"+
						"The command returned no error. Check the screenshot for the result.", target)

				imageBytes, err = browser.Screenshot()
				if err != nil {
					fmt.Println("Error capturing screenshot after type action:", err)
					break workflowloop
				}
				errWrite := os.WriteFile("images/after-type-"+strconv.Itoa(i)+".png", imageBytes, 0600)
				if errWrite != nil {
					fmt.Println("Error saving screenshot after type action:", errWrite)
					break workflowloop
				}
				fmt.Println("Saved after-type.png", i)

			case "read":
				// fmt.Println("Read action is not implemented yet. Ignoring.")
				// target, targetOk := account.Arguments["target"].(string)
				// if !targetOk{
				// 	fmt.Println("Invalid type arguments: exptected target and input")
				// }


				// imageBytes, err = browser.Screenshot()
				// if err != nil {
				// 	fmt.Println("Error capturing screenshot after read action:", err)
				// 	break workflowloop
				// }

				parsedWords, recognizedErr := model.RecognizeWords(imageBytes, ctx)
				if recognizedErr != nil {
					fmt.Println("Error creating OCR list : %w\n", recognizedErr)
					break workflowloop
				}

				amount, errAccount := model.FindTableCellText(parsedWords, "15897", "Available")
				if errAccount != nil {
					previousResult = fmt.Sprintf("Error finding account amount %w", errAccount)
					fmt.Println("Error finding account amount:", errAccount)
					break workflowloop
				}

				fmt.Println("Found account amount:", amount)
				
				previousResult = fmt.Sprintf("Found the result for the availiable available account 15897 for the amount of ", amount)

				imageBytes, err := browser.Screenshot()
				if err != nil {
					fmt.Println("Error capturing screenshot after read", err)
					break workflowloop
				}

				errWrite := os.WriteFile("images/after-read-" +strconv.Itoa(i) + ".png", imageBytes, 0600)
				if errWrite != nil {
					fmt.Println("Error saving screenshot after read: ", errWrite)
					break workflowloop
				}

				fmt.Println("Saved after-read.png", i)

			default:
				fmt.Println("Unknown action:", action.FunctionName)
			}
		}

		fmt.Println("Workflow stopped.")

	// -------------------------------------------------------------------------------
	// if len(os.Args) != 2 {
	// 	fmt.Println("Usage: go run ./cmd/ocr-check <screenshot-path>")
	// 	return
	// }

	// imageBytes, err := os.ReadFile("images/after-click-5.png")
	// if err != nil {
	// 	fmt.Println("Cannot read screenshot:", err)
	// 	return
	// }

	// // Limit how long the OCR process can run.
	// ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	// defer cancel()

	// // Run Tesseract OCR on the screenshot and capture its output.
	// cmd := exec.CommandContext(
	// 	ctx,
	// 	"tesseract",
	// 	"stdin",
	// 	"stdout",
	// 	"-l", "eng",
	// 	"tsv",
	// )

	// // Send the screenshot bytes to Tesseract.
	// cmd.Stdin = bytes.NewReader(imageBytes)

	// // Keep diagnostic messages separate from recognized text.

	// var diagnostics bytes.Buffer
	// cmd.Stderr = &diagnostics

	// // Start Tesseract and wait for its output.
	// output, err := cmd.Output()
	// if err != nil {
	// 	fmt.Println("OCR failed:", err)
	// 	fmt.Println(diagnostics.String())
	// 	return
	// }

	// // fmt.Print(string(output))

	// ParsedWords, err := model.ParseOCRTSV(output)
	// if err != nil {
	// 	fmt.Println("Error parsing OCR output:", err)
	// 	return
	// }

	// fmt.Println(ParsedWords)

	// amount, errAccount := model.FindTableCellText(ParsedWords, "15897", "Available")

	// if errAccount != nil {
	// 	fmt.Println("Error finding account amount:", errAccount)
	// 	return
	// }

	// fmt.Println("Found account amount:", amount)
}
