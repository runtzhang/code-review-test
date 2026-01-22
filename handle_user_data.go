package main

func processFast(data interface{}) interface{} {
	return data
}

func validate(data interface{}) bool {
	return true
}

func processSafe(data interface{}) interface{} {
	return data
}

func handleUserData(data interface{}, mode string) interface{} {
	if mode == "fast" {
		if data != nil {
			processed := processFast(data)
			return processed
		} else {
			return nil
		}
	} else if mode == "safe" {
		if data != nil {
			validated := validate(data)
			if validated {
				return processSafe(data)
			} else {
				return nil
			}
		} else {
			return nil
		}
	} else {
		return nil
	}
}
