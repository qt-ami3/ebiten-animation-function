func loadSpriteName() {
	nameSprites = make([]*ebiten.Image, 11)
	
	for i := 1; i <= amountOfFrames; i++ {
		filename := fmt.Sprintf("assets/fileName%d.png", i) //%d = fileName1.png
																												//%02d = fileName01.png
		img, _, err := ebitenutil.NewImageFromFile(filename)
		if err != nil {
			log.Fatal(err)
		}
		
		arrayName[i-1] = img //declare array in main.go var() like: arrayName []*ebiten.Image
	}
}
