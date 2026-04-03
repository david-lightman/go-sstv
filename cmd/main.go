package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"

	imageservice "github.com/david-lightman/go-sstv/internal/image"
	messageservice "github.com/david-lightman/go-sstv/internal/message"
	"github.com/david-lightman/go-sstv/internal/rendering"
	"github.com/david-lightman/go-sstv/internal/ui"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

func main() {
	log.Println("Application starting...")

	imgSvc := imageservice.NewService()
	msgSvc := messageservice.NewService()
	renderer := rendering.NewEngine()
	log.Println("Backend services initialized.")

	// PRE-POPULATE DATA FOR TESTING
	baseImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(baseImg, baseImg.Bounds(), &image.Uniform{color.RGBA{20, 40, 60, 255}}, image.Point{}, draw.Src)
	imgSvc.Add("background_dark", baseImg)
	msgSvc.AddTemplate("cq_call", "CQ CQ de {CALLSIGN}")

	// 2. Inject the services into a new workflow controller.
	controller := workflow.NewController(imgSvc, msgSvc, renderer)
	log.Println("Workflow controller initialized.")

	// 3. Create the UI, passing in the controller.
	appUI := ui.NewAppUI(controller)
	log.Println("UI initialized.")

	// 4. Start the UI. This will open the application window.
	// This call blocks until the app is closed.
	appUI.Start()

	log.Println("Application closing.")
}

// runWorkflowControllerTest initializes all services and tests the controller.
func runWorkflowControllerTest() {
	log.Println(">>> Running Workflow Controller Test...")

	// 1. Initialize all our services.
	imgSvc := imageservice.NewService()
	msgSvc := messageservice.NewService()
	renderer := rendering.NewEngine()

	// 2. Inject the services into a new controller.
	controller := workflow.NewController(imgSvc, msgSvc, renderer)
	log.Println("Controller initialized.")

	// 3. Prepare the data needed for the workflow.
	//    a. Create and add a base image to the image service.
	baseImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(baseImg, baseImg.Bounds(), &image.Uniform{C: color.RGBA{20, 40, 60, 255}}, image.Point{}, draw.Src)
	imageID := "background_dark"
	if err := imgSvc.Add(imageID, baseImg); err != nil {
		log.Fatalf("Workflow test setup failed: %v", err)
	}
	//    b. Add a message template to the message service.
	templateID := "cq_call"
	templateText := "CQ CQ de W1AW"
	if err := msgSvc.AddTemplate(templateID, templateText); err != nil {
		log.Fatalf("Workflow test setup failed: %v", err)
	}
	log.Println("Services populated with test data.")

	// 4. Execute the workflow.
	//    (For this test, the `data` map is empty as our template is simple).
	log.Println("Executing GenerateImageFromTemplate workflow...")
	finalImage, err := controller.GenerateImageFromTemplate(imageID, templateID, nil)
	if err != nil {
		log.Fatalf("Workflow execution failed: %v", err)
	}

	// 5. Save the final output to verify the result.
	outFile, err := os.Create("final_output.png")
	if err != nil {
		log.Fatalf("Workflow test failed, could not create file: %v", err)
	}
	defer outFile.Close()

	if err := png.Encode(outFile, finalImage); err != nil {
		log.Fatalf("Workflow test failed, could not encode png: %v", err)
	}

	log.Println("<<< Workflow Controller Test successful. 'final_output.png' created.")
}

// runRenderingEngineTest isolates the test for the rendering package.
func runRenderingEngineTest() {
	log.Println(">>> Running Rendering Engine Test...")

	// 1. Create a dummy base image.
	baseImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(baseImg, baseImg.Bounds(), &image.Uniform{C: color.RGBA{50, 50, 150, 255}}, image.Point{}, draw.Src)

	// 2. Instantiate the engine and define options.
	engine := rendering.NewEngine()
	renderOpts := rendering.RenderOptions{
		FontPath: "LiberationSans-Regular.ttf", // Assumes font is in root
		FontSize: 24,
		DPI:      72,
		Color:    color.White,
	}

	// 3. Render the text.
	finalImg, err := engine.RenderTextOnImage(baseImg, "CQ DX, this is Go-SSTV!", renderOpts)
	if err != nil {
		log.Fatalf("Rendering engine test failed: %v", err)
	}

	// 4. Save the output.
	outFile, err := os.Create("output.png")
	if err != nil {
		log.Fatalf("Rendering engine test failed, could not create file: %v", err)
	}
	defer outFile.Close()
	png.Encode(outFile, finalImg)

	log.Println("<<< Rendering Engine Test successful. 'output.png' created.")
}

// runImageServiceTest isolates the test for the image package.
func runImageServiceTest() {
	log.Println(">>> Running Image Service Test...")

	// 1. Initialize the service.
	imgService := imageservice.NewService()

	// 2. Load an image from a file.
	imagePath := "output.png"
	myImage, err := imgService.LoadFromFile(imagePath)
	if err != nil {
		log.Fatalf("Image service test failed: %v. Make sure '%s' exists.", err, imagePath)
	}

	// 3. Add the loaded image to the service.
	imageID := "base_template_1"
	if err := imgService.Add(imageID, myImage); err != nil {
		log.Fatalf("Image service test failed: %v", err)
	}

	// 4. Retrieve the image from the service.
	retrievedImg, err := imgService.Get(imageID)
	if err != nil {
		log.Fatalf("Image service test failed: %v", err)
	}

	// 5. Verify the result.
	if retrievedImg != nil && retrievedImg.Bounds() == myImage.Bounds() {
		log.Println("<<< Image Service Test successful. Image loaded, stored, and retrieved.")
	} else {
		log.Fatalf("Image service test failed: Retrieved image is invalid.")
	}
}

// runMessageServiceTest is the new test function for our message service.
func runMessageServiceTest() {
	log.Println(">>> Running Message Service Test...")

	// 1. Initialize the service.
	msgService := messageservice.NewService()

	// 2. Add a message template.
	templateID := "cq_call"
	templateText := "CQ DX de {CALLSIGN}"
	if err := msgService.AddTemplate(templateID, templateText); err != nil {
		log.Fatalf("Message service test failed: %v", err)
	}

	// 3. Retrieve the template.
	retrievedTmpl, err := msgService.GetTemplate(templateID)
	if err != nil {
		log.Fatalf("Message service test failed: %v", err)
	}

	// 4. Verify the result.
	if retrievedTmpl == templateText {
		log.Println("<<< Message Service Test successful. Template stored and retrieved correctly.")
	} else {
		log.Fatalf("Message service test failed: Retrieved template is incorrect.")
	}
}
