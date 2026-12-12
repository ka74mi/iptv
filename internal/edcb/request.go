//declscope:namespace wire

package edcb

import (
	"encoding/binary"
	"time"
)

//declscope:shared
func encodeEnumPgInfoEx(start, end time.Time) []byte {
	// 検索キー4要素: [onid/tsid/sidのマスク][同]（0xffffffffffff = 全サービス対象）、
	// [開始時刻の始点][終点]（FILETIME）。
	keys := make([]byte, 0, 32)
	keys = binary.LittleEndian.AppendUint64(keys, 0xffffffffffff)
	keys = binary.LittleEndian.AppendUint64(keys, 0xffffffffffff)
	keys = binary.LittleEndian.AppendUint64(keys, timeToFileTime(start))
	keys = binary.LittleEndian.AppendUint64(keys, timeToFileTime(end))

	// vector<LONGLONG>: [size:4（自身とcountを含む）][count:4][要素...]
	payload := make([]byte, 0, 8+len(keys))
	payload = binary.LittleEndian.AppendUint32(payload, uint32(8+len(keys)))
	payload = binary.LittleEndian.AppendUint32(payload, 4)
	payload = append(payload, keys...)
	return payload
}

//declscope:shared
func encodeNwTVIDSetCh(nwtvID int32, onid, tsid, sid uint16) []byte {
	w := newWriter()
	pos := len(w.buf)
	w.writeInt(0) // サイズ仮置き（後で書き換え）
	w.writeInt(1) // use_sid=1（onid/tsid/sidで指定）
	w.writeUshort(onid)
	w.writeUshort(tsid)
	w.writeUshort(sid)
	w.writeInt(1)      // use_bon_ch=1（ID・送信モードを個別指定）
	w.writeInt(nwtvID) // space_or_id=NetworkTV ID
	w.writeInt(2)      // ch_or_mode=2（TCP）
	binary.LittleEndian.PutUint32(w.buf[pos:], uint32(len(w.buf)-pos))
	return w.buf
}

//declscope:shared
func encodeInt(v int32) []byte {
	w := newWriter()
	w.writeInt(v)
	return w.buf
}

//declscope:shared
func encodeFileCopy2(names []string) []byte {
	w := newWriter()
	w.writeUshort(5) // CMD_VER
	// vector<string>
	pos := len(w.buf)
	w.writeInt(0) // サイズ仮置き
	w.writeInt(int32(len(names)))
	for _, name := range names {
		w.writeString(name)
	}
	binary.LittleEndian.PutUint32(w.buf[pos:], uint32(len(w.buf)-pos))
	return w.buf
}
