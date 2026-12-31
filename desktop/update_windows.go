package main

import "os"

func markDownload(path string) error {
	return os.WriteFile(path+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\nHostUrl="+updateBase+archiveName("windows")+"\r\n"), 0600)
}
