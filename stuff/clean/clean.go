package clean

import (
	"fmt"
	"os"
	"path/filepath"
)

func Clean_tmp() {
	// clear serker's tmp dir
	tmp_dir := os.TempDir()
	serker_tmp := filepath.Join(tmp_dir, "serker")
	// get count of files
	files, err := os.ReadDir(serker_tmp)
	if err != nil {
		panic(err)
	}
	file_count := len(files)

	if file_count == 0 {
		fmt.Println("no files to remove from tmp dir")
		return
	}

	// remove all contents of serker's tmp dir
	err = os.RemoveAll(serker_tmp)
	if err != nil {
		panic(err)
	}

	// print file count
	fmt.Printf("removed %d files from tmp dir\n", file_count)

	// recreate serker's tmp dir
	err = os.MkdirAll(serker_tmp, 0755)
	if err != nil {
		panic(err)
	}
}
