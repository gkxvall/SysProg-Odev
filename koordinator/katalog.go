package koordinator

import (
	"os"
	"sync"
)

const (
turKayit uint8 = 1
turShard uint8 = 2
)

type Katalog struct {
	mu      sync.Mutex
	dosya  *os.File
	kayitlar map[uint64][]uint32 // id → düğüm id
	shardlar map[uint32][]uint32  // düğüm id → tür
	yaziliyor map[uint64]bool // id → yazılıyor mu
}

	func(k *Katalog) BaslatEkle(id uint64) error {
		k.mu.Lock()
		defer k.mu.Unlock()
			if _,var_:= k.kayitlar[id];var_{
				return ErrVar
			}
			if _,var_:= k.yaziliyor[id];var_{
				return ErrVar
			}
		k.yaziliyor[id] = true
		return nil
	}

	func (k *Katalog) VarMi(id uint64) bool{
		k.mu.Lock()
		defer k.mu.Unlock()
		
		if _,var_ :=k.kayitlar[id];var_{
			return true
		}
		return false
	}

	func (k *Katalog) Kopyalar(id uint64) ([]uint32,bool){
		k.mu.Lock()
		defer k.mu.Unlock()
		if kopyalar, var_ := k.kayitlar[id]; var_{
			sonuc := make([]uint32,len(kopyalar))
			copy(sonuc,kopyalar)
			return sonuc,true
		}
		return nil,false
	}
	func (k *Katalog) ShardDugumleri(shard uint32) ([]uint32,bool) {
		k.mu.Lock()
		defer k.mu.Unlock()
		if dugumler,var_ := k.shardlar[shard]; var_{
			sonuc := make([]uint32,len(dugumler))
			copy(sonuc,dugumler)
			return sonuc,true
		}
		return nil,false

	}

	func (k *Katalog) Toplam () int {
		k.mu.Lock()
		defer k.mu.Unlock()
		return len(k.kayitlar)
	}