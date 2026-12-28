package discord

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
	"time"

	"golang.org/x/sys/windows"
)

type Activity struct {
	Name    string
	Image   string
	Text    string
	Small   string
	Details string
	State   string
	Since   int64
}

type Client struct {
	pipe  *os.File
	id    string
	count int
}

const wait = 4 * time.Second

func open(prefix string) (*os.File, error) {
	for i := range 10 {
		name, err := windows.UTF16PtrFromString(prefix + strconv.Itoa(i))
		if err != nil {
			return nil, err
		}
		h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_ANONYMOUS, 0)
		if err == nil {
			return os.NewFile(uintptr(h), "discord"), nil
		}
	}
	return nil, errors.New("discord_closed")
}

func (c *Client) send(op uint32, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	data := binary.LittleEndian.AppendUint32(nil, op)
	data = binary.LittleEndian.AppendUint32(data, uint32(len(body)))
	_, err = c.pipe.Write(append(data, body...))
	return err
}

func (c *Client) receive() error {
	for {
		var head [8]byte
		if _, err := io.ReadFull(c.pipe, head[:]); err != nil {
			return err
		}
		op, size := binary.LittleEndian.Uint32(head[:]), binary.LittleEndian.Uint32(head[4:])
		if size > 1<<20 {
			return errors.New("too long")
		}
		body := make([]byte, size)
		if _, err := io.ReadFull(c.pipe, body); err != nil {
			return err
		}
		switch op {
		case 2:
			var why struct{ Code int }
			_ = json.Unmarshal(body, &why)
			if why.Code == 4000 {
				return errors.New("discord_id")
			}
			return errors.New("closed")
		case 3:
			if err := c.send(4, json.RawMessage(body)); err != nil {
				return err
			}
			continue
		}
		var reply struct {
			Evt  string
			Data struct{ Message string }
		}
		if err := json.Unmarshal(body, &reply); err != nil {
			return err
		}
		if reply.Evt == "ERROR" {
			return errors.New(reply.Data.Message)
		}
		return nil
	}
}

func (c *Client) Set(id string, a *Activity) error { return c.set(`\\.\pipe\discord-ipc-`, id, a) }

func (c *Client) set(prefix, id string, a *Activity) (err error) {
	defer func() {
		if err != nil {
			c.Close()
		}
	}()
	if c.pipe != nil && c.id != id {
		c.Close()
	}
	if c.pipe == nil {
		if a == nil {
			return nil
		}
		if c.pipe, err = open(prefix); err != nil {
			return err
		}
		c.id = id
		if err := c.pipe.SetDeadline(time.Now().Add(wait)); err != nil {
			return err
		}
		if err := c.send(0, map[string]any{"v": 1, "client_id": id}); err != nil {
			return err
		}
		if err := c.receive(); err != nil {
			return err
		}
	}
	if err := c.pipe.SetDeadline(time.Now().Add(wait)); err != nil {
		return err
	}
	args := map[string]any{"pid": os.Getpid()}
	if a != nil {
		v := map[string]any{"type": 0, "timestamps": map[string]int64{"start": a.Since}, "instance": false, "created_at": time.Now().UnixMilli()}
		for key, text := range map[string]string{"name": a.Name, "details": a.Details, "state": a.State} {
			if len([]rune(text)) >= 2 {
				v[key] = text
			}
		}
		if a.Image != "" {
			assets := map[string]string{"large_image": a.Image}
			if len([]rune(a.Text)) >= 2 {
				assets["large_text"] = a.Text
			}
			if a.Small != "" {
				assets["small_image"], assets["small_text"] = a.Small, "LagGo"
			}
			v["assets"] = assets
		}
		args["activity"] = v
	}
	c.count++
	if err := c.send(1, map[string]any{"cmd": "SET_ACTIVITY", "args": args, "nonce": strconv.Itoa(c.count)}); err != nil {
		return err
	}
	return c.receive()
}

func (c *Client) Close() {
	if c.pipe != nil {
		c.pipe.Close()
		c.pipe = nil
	}
}
