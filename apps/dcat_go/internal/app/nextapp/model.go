package nextapp

import (
	"dcat/internal/storages/mvsv2"
	"time"
)

const (
	FTYPE_DIR  = 0
	FTYPE_FILE = 1
)

type Volume struct {
	Description VolumeDescription
	Records     []FileRecord
}

type VolumeDescription struct {
	ID          int
	Created     time.Time // дата создания(unix timestamp)
	Icon        int       // icon_id
	Name        string    // название тома
	ScanPath    string    // путь сканирования
	Description string    // произвольное описание
}

type FileRecord struct {
	ID       int64
	ParentID int64
	Size     int64
	FType    int // тип, 0 - каталог, 1 - файл
	Name     string
	CTime    time.Time
}

// func toBSS(val Volume) bssv2.Volume {

// 	bRecords := []bssv2.FileRecord{}
// 	for _, r := range val.Records {
// 		bRecords = append(bRecords, bssv2.FileRecord{
// 			ID:     r.ID,
// 			Parent: r.ParentID,
// 			Name:   r.Name,
// 			Size:   r.Size,
// 			FType:  r.FType,
// 			CTime:  uint64(r.ModTime.Unix()),
// 		})
// 	}

// 	return bssv2.Volume{
// 		Description: bssv2.VolumeDescription{
// 			Created:     uint64(val.Description.Created.Unix()),
// 			Icon:        uint16(val.Description.Icon),
// 			Name:        val.Description.Name,
// 			ScanPath:    val.Description.ScanPath,
// 			Description: val.Description.Description,
// 			Records:     uint64(len(bRecords)),
// 		},
// 		Records: bRecords,
// 	}
// }

// func fromBBSVolume(val bssv2.Volume, filePath string) Volume {

// 	sRecords := []FileRecord{}
// 	for _, r := range val.Records {
// 		sRecords = append(sRecords, FileRecord{
// 			ID:       r.ID,
// 			ParentID: r.Parent,
// 			Name:     r.Name,
// 			Size:     r.Size,
// 			FType:    r.FType,
// 			ModTime:  time.Unix(int64(r.CTime), 0),
// 		})
// 	}

// 	return Volume{
// 		// Description: fromBSSVolumeDescription(val.Description, filePath),
// 		Records: sRecords,
// 	}
// }

func fromDBVolume(vd mvsv2.DBVolume) VolumeDescription {
	return VolumeDescription{
		ID:          vd.ID,
		Created:     vd.Created,
		Icon:        vd.VType,
		Name:        vd.Name,
		ScanPath:    vd.ScanPath,
		Description: vd.Description,
	}
}

func fromDBFile(fr mvsv2.DBFile) FileRecord {
	return FileRecord{
		ID:       fr.ID,
		ParentID: fr.ParentID,
		Name:     fr.Name,
		Size:     fr.Size,
		FType:    fr.FType,
		CTime:    fr.CTime,
	}
}

func toDBVolume(vd VolumeDescription) mvsv2.DBVolume {
	return mvsv2.DBVolume{
		ID:          vd.ID,
		Created:     vd.Created,
		VType:       vd.Icon,
		Name:        vd.Name,
		ScanPath:    vd.ScanPath,
		Description: vd.Description,
	}
}

func toDBFile(fr FileRecord) mvsv2.DBFile {
	return mvsv2.DBFile{
		ID:       fr.ID,
		ParentID: fr.ParentID,
		Name:     fr.Name,
		Size:     fr.Size,
		FType:    fr.FType,
		CTime:    fr.CTime,
	}
}
