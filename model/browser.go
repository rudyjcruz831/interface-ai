package model

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"
)

type Browser struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func NewBrowser(parent context.Context) *Browser {
	ctx, cancel := chromedp.NewContext(parent)
	return &Browser{
		ctx:    ctx,
		cancel: cancel,
	}
}

func (b *Browser) Navigate(url string) error {
	// Implement the logic to navigate to a URL using chromedp or any other method.
	// For example, you can use chromedp to navigate to a page.
	return chromedp.Run(b.ctx,
		chromedp.EmulateViewport(1920, 1080, chromedp.EmulateScale(1.0)),
		chromedp.Navigate(url),
	)
}


// Screenshot captures a screenshot of the current page and returns the image bytes.
func (b *Browser) Screenshot() ([]byte, error) {
	// Implement the logic to capture a screenshot using chromedp or any other method.
	// For example, you can use chromedp to navigate to a page and capture a screenshot.
	// Return the screenshot bytes and any error encountered.
	var imageBytes []byte
	err := chromedp.Run(b.ctx,
		chromedp.CaptureScreenshot(&imageBytes),
	)
	if err != nil {
		return nil, err
	}
	return imageBytes, nil
}

func (b *Browser) Click(target string, x, y float64) error {
	// Implement the logic to click on an element using chromedp or any other method.
	// For example, you can use chromedp to click on an element at a specific position.
	// Return any error encountered.
	// fmt.Println("Clicking on target:", target, "at position:", x, y)
	err := chromedp.Run(b.ctx, chromedp.MouseClickXY(x, y))
	if err != nil {
		return err
	}

	return nil
}

func (b *Browser) TypeText(target string, userCredentials map[string]string) error {
	// Implement the logic to type text into an input field using chromedp or any other method.
	// For example, you can use chromedp to type text into an input field.
	// Return any error encountered.
	// value = "dummyUser"
	input, ok := userCredentials[target]
	if !ok {
		return fmt.Errorf("unknown input name: %s", target)
	}

	return chromedp.Run(b.ctx, chromedp.KeyEvent(input))
}

func (b *Browser) Read(target string) (string, error) {
	// Implement the logic to read the value of an input field using chromedp or any other method.
	// For example, you can use chromedp to read the value of an input field.
	// Return the value and any error encountered.
	var value string
	err := chromedp.Run(b.ctx, chromedp.Value(target, &value))
	if err != nil {
		return "", err
	}
	return value, nil
}

func (b *Browser) GetCurrentURL() (string, error) {
	// Implement the logic to get the current URL using chromedp or any other method.
	// For example, you can use chromedp to get the current URL.
	var currentURL string
	err := chromedp.Run(b.ctx, chromedp.Location(&currentURL))
	if err != nil {
		return "", err
	}
	return currentURL, nil
}

func (b *Browser) Close() {
	b.cancel()
}
