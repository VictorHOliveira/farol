package main

import (
	"os/exec"
	"runtime"
	"syscall"
	"unsafe"
)

// No Windows o Farol não tem janela preta: fica um ícone perto do relógio.
// Tudo aqui usa só as funções do próprio Windows.

var (
	u32      = syscall.NewLazyDLL("user32.dll")
	sh32     = syscall.NewLazyDLL("shell32.dll")
	pNotify  = sh32.NewProc("Shell_NotifyIconW")
	pDefProc = u32.NewProc("DefWindowProcW")
	pPostar  = u32.NewProc("PostMessageW")
	pLoadImg = u32.NewProc("LoadImageW")
	trabalho uintptr // agrupa os motores: se o Farol morrer, eles morrem junto
)

func w16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

// semJanela evita que kiwix, IA e cortador de mapas abram a própria janela preta.
func semJanela(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func prenderFilho(pid int) {
	if trabalho == 0 {
		h, _, _ := k32.NewProc("CreateJobObjectW").Call(0, 0)
		if h == 0 {
			return
		}
		var lim struct { // JOBOBJECT_EXTENDED_LIMIT_INFORMATION
			t1, t2         int64
			limites        uint32
			min, max       uintptr
			ativos         uint32
			afin           uintptr
			prio, classe   uint32
			io             [6]uint64
			m1, m2, m3, m4 uintptr
		}
		lim.limites = 0x2000 // encerrar todos quando o dono fechar
		if r, _, _ := k32.NewProc("SetInformationJobObject").Call(h, 9, uintptr(unsafe.Pointer(&lim)), unsafe.Sizeof(lim)); r == 0 {
			return
		}
		trabalho = h
	}
	p, err := syscall.OpenProcess(0x0101, false, uint32(pid)) // TERMINATE | SET_QUOTA
	if err == nil {
		k32.NewProc("AssignProcessToJobObject").Call(trabalho, uintptr(p))
		_ = syscall.CloseHandle(p)
	}
}

func avisarErro(msg string) {
	u32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(w16(msg))), uintptr(unsafe.Pointer(w16("Farol"))), 0x10|0x10000)
}

type notificacao struct { // NOTIFYICONDATAW
	tam       uint32
	janela    uintptr
	id        uint32
	usa       uint32
	mensagem  uint32
	icone     uintptr
	dica      [128]uint16
	est, masc uint32
	info      [256]uint16
	versao    uint32
	titulo    [64]uint16
	marcas    uint32
	guid      [16]byte
	balao     uintptr
}

func copiar16(d []uint16, s string) {
	x, _ := syscall.UTF16FromString(s)
	if len(x) > len(d) {
		x = append(x[:len(d)-1], 0)
	}
	copy(d, x)
}

const msgIcone = 0x8001

// mostrarIcone cria o ícone e devolve a função que o retira.
func mostrarIcone(abrir, encerrar func()) func() {
	pronta := make(chan uintptr, 1)
	go func() {
		runtime.LockOSThread() // janela e mensagens pertencem a esta thread
		inst, _, _ := k32.NewProc("GetModuleHandleW").Call(0)
		lado, _, _ := u32.NewProc("GetSystemMetrics").Call(49) // tamanho do ícone pequeno
		icone, _, _ := pLoadImg.Call(inst, 1, 1, lado, lado, 0)
		if icone == 0 {
			icone, _, _ = u32.NewProc("LoadIconW").Call(0, 32512)
		}
		refeita, _, _ := u32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(w16("TaskbarCreated"))))
		var n notificacao
		por := func(balao bool) {
			n.tam = uint32(unsafe.Sizeof(n))
			n.id, n.usa, n.mensagem, n.icone = 1, 0x7, msgIcone, icone
			copiar16(n.dica[:], "Farol está aberto. Clique para abrir ou encerrar")
			if balao {
				n.usa |= 0x10
				n.marcas = 1
				copiar16(n.titulo[:], "Farol está aberto")
				copiar16(n.info[:], "Fica aqui, perto do relógio. Antes de retirar o pendrive, clique no ícone e escolha Encerrar.")
			}
			pNotify.Call(0, uintptr(unsafe.Pointer(&n)))
		}
		menu := func(h uintptr) {
			m, _, _ := u32.NewProc("CreatePopupMenu").Call()
			item := u32.NewProc("AppendMenuW")
			item.Call(m, 0, 1, uintptr(unsafe.Pointer(w16("Abrir o Farol"))))
			item.Call(m, 0x800, 0, 0)
			item.Call(m, 0, 2, uintptr(unsafe.Pointer(w16("Encerrar"))))
			var p struct{ x, y int32 }
			u32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
			u32.NewProc("SetForegroundWindow").Call(h) // sem isto o menu não fecha ao clicar fora
			r, _, _ := u32.NewProc("TrackPopupMenu").Call(m, 0x100|0x20, uintptr(p.x), uintptr(p.y), 0, h, 0)
			pPostar.Call(h, 0, 0, 0)
			u32.NewProc("DestroyMenu").Call(m)
			switch r {
			case 1:
				go abrir()
			case 2:
				go encerrar()
			}
		}
		proc := syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
			switch {
			case msg == msgIcone && lp&0xffff == 0x203: // clique duplo
				go abrir()
				return 0
			case msg == msgIcone && (lp&0xffff == 0x202 || lp&0xffff == 0x205):
				menu(h)
				return 0
			case refeita != 0 && msg == refeita: // o Explorer reiniciou
				por(false)
				return 0
			case msg == 0x16 && wp != 0: // o Windows está desligando
				encerrar()
				return 0
			case msg == 0x10: // pedido para fechar
				go encerrar()
				return 0
			}
			r, _, _ := pDefProc.Call(h, msg, wp, lp)
			return r
		})
		var c struct { // WNDCLASSEXW
			tam, estilo   uint32
			proc          uintptr
			ex1, ex2      int32
			inst, ic, cur uintptr
			fundo         uintptr
			menu, nome    *uint16
			icp           uintptr
		}
		c.tam, c.proc, c.inst, c.nome = uint32(unsafe.Sizeof(c)), proc, inst, w16("FarolIcone")
		u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
		h, _, _ := u32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(c.nome)), uintptr(unsafe.Pointer(w16("Farol"))), 0, 0, 0, 0, 0, 0, 0, inst, 0)
		n.janela = h
		if h != 0 {
			por(true)
		}
		pronta <- h
		if h == 0 {
			return
		}
		var m struct { // MSG
			h      uintptr
			msg    uint32
			w, l   uintptr
			quando uint32
			x, y   int32
			resto  uint32
		}
		for {
			r, _, _ := u32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			u32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
			u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	h := <-pronta
	return func() {
		if h != 0 {
			n := notificacao{janela: h, id: 1}
			n.tam = uint32(unsafe.Sizeof(n))
			pNotify.Call(2, uintptr(unsafe.Pointer(&n)))
		}
	}
}
