package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/its-Sohan/till/internal/db"
	"github.com/its-Sohan/till/internal/models"
)

var (
	styleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	styleHeader   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	styleCursor   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	styleSel      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("228")).Background(lipgloss.Color("236"))
	styleOK       = lipgloss.NewStyle().Foreground(lipgloss.Color("83"))
	styleErr      = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleDim      = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	styleAmt      = lipgloss.NewStyle().Foreground(lipgloss.Color("228"))
	styleLabel    = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	styleTotalAmt = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("228")).Background(lipgloss.Color("20")).Padding(0, 6).Align(lipgloss.Center)
	styleBigAmt   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("228")).Background(lipgloss.Color("20")).Padding(0, 4)
	styleChange   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("83"))
	styleRoundAmt = lipgloss.NewStyle().Foreground(lipgloss.Color("215"))
)

type paymentStep int

const (
	stepCart paymentStep = iota
	stepPayMethod
	stepCashEntry
	stepDone
)

var paymentMethods = []string{"Cash", "bKash", "Nagad", "Card", "Bank Transfer"}

type productFoundMsg models.Product
type errMsg struct{ Err error }
type saleSavedMsg struct{}
type tickMsg time.Time

type CartModel struct {
	db           *db.DB
	cart         []models.LineItem
	cursor       int
	searchInput  textinput.Model
	inputFocused bool
	statusMsg    string
	width        int
	height       int

	step            paymentStep
	payCursor       int
	cashInput       textinput.Model
	tenderedAmount  int64
	originalTotal   int64
	roundedTotal    int64
	roundingDiff    int64
	roundingForShop bool
	changeAmount    int64
}

func NewCartModel(database *db.DB) CartModel {
	ti := textinput.New()
	ti.Placeholder = "Enter product code..."
	ti.CharLimit = 50
	ti.Width = 36
	ti.Focus()

	ci := textinput.New()
	ci.Placeholder = "0"
	ci.CharLimit = 10
	ci.Width = 20

	return CartModel{
		db:           database,
		cart:         []models.LineItem{},
		cursor:       0,
		searchInput:  ti,
		inputFocused: true,
		statusMsg:    "Ready — Enter product code",
		width:        80,
		height:       24,
		cashInput:    ci,
	}
}

func (m CartModel) Init() tea.Cmd {
	return nil
}

func (m CartModel) cw() int {
	w := m.width - 10
	if w < 52 {
		w = 52
	}
	if w > 78 {
		w = 78
	}
	return w
}

func (m CartModel) styleBorder() lipgloss.Style {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("60")).Padding(0, 2).Width(m.cw())
}

func (m CartModel) styleCenter() lipgloss.Style {
	return lipgloss.NewStyle().Width(m.cw()).Align(lipgloss.Center)
}

func fmtPaisa(p int64) string {
	sign := ""
	if p < 0 {
		sign = "-"
		p = -p
	}
	return fmt.Sprintf("%s৳%.2f", sign, float64(p)/100)
}

func roundTotal(amount int64) (rounded int64, diff int64, forShop bool) {
	rem := amount % 500
	if rem == 0 {
		return amount, 0, false
	}
	if rem <= 300 {
		rounded = amount - rem
		diff = rem
		forShop = false
	} else {
		rounded = amount + (500 - rem)
		diff = 500 - rem
		forShop = true
	}
	return
}

// --- Update ---

func (m CartModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKeys(msg)
	case productFoundMsg:
		return m.handleProductFound(models.Product(msg))
	case errMsg:
		m.statusMsg = fmt.Sprintf("Error: %v", msg.Err)
		if m.step == stepCart {
			m.searchInput.SetValue("")
			m.searchInput.Focus()
			m.inputFocused = true
		}
		return m, nil
	case saleSavedMsg:
		m.step = stepDone
		return m, tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
			return tickMsg(t)
		})
	case tickMsg:
		m.cart = nil
		m.cursor = 0
		m.step = stepCart
		m.statusMsg = "Ready — Enter product code"
		m.searchInput.SetValue("")
		m.searchInput.Focus()
		m.inputFocused = true
		m.cashInput.SetValue("")
		m.cashInput.Blur()
		return m, nil
	}
	return m, nil
}

func (m CartModel) handleKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.step {
	case stepCart:
		return m.handleCartKeys(msg)
	case stepPayMethod:
		return m.handlePayMethodKeys(msg)
	case stepCashEntry:
		return m.handleCashEntryKeys(msg)
	case stepDone:
		return m, nil
	}
	return m, nil
}

// --- Cart keys ---

func (m CartModel) handleCartKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "ctrl+q":
		return m, tea.Quit
	case "ctrl+f":
		if !m.inputFocused {
			m.inputFocused = true
			m.searchInput.Focus()
			m.searchInput.SetValue("")
			m.statusMsg = "Scan or enter product code..."
		}
		return m, nil
	case "esc":
		if m.inputFocused {
			m.inputFocused = false
			m.searchInput.Blur()
			m.searchInput.SetValue("")
			m.statusMsg = "Ready — Ctrl+F to scan, Ctrl+S to complete sale"
		}
		return m, nil
	case "enter":
		if m.inputFocused {
			code := strings.TrimSpace(m.searchInput.Value())
			if code != "" {
				return m, lookupProduct(m.db, code)
			}
		}
		return m, nil
	case "ctrl+s":
		if m.inputFocused {
			break
		}
		if len(m.cart) == 0 {
			m.statusMsg = "Cart is empty — add items first"
			return m, nil
		}
		m.originalTotal = cartSum(m.cart)
		rounded, diff, forShop := roundTotal(m.originalTotal)
		m.roundedTotal = rounded
		m.roundingDiff = diff
		m.roundingForShop = forShop
		if diff == 0 {
			m.roundedTotal = m.originalTotal
		}
		m.payCursor = 0
		m.step = stepPayMethod
		return m, nil
	case "ctrl+d":
		if m.inputFocused {
			break
		}
		if len(m.cart) == 0 {
			return m, nil
		}
		removed := m.cart[m.cursor]
		m.cart = append(m.cart[:m.cursor], m.cart[m.cursor+1:]...)
		if m.cursor >= len(m.cart) && m.cursor > 0 {
			m.cursor--
		}
		m.statusMsg = fmt.Sprintf("Removed %s", removed.Product.Name)
		return m, nil
	case "ctrl+n", "down":
		if m.inputFocused {
			break
		}
		if m.cursor < len(m.cart)-1 {
			m.cursor++
		}
		return m, nil
	case "ctrl+p", "up":
		if m.inputFocused {
			break
		}
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil
	}

	if m.inputFocused {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		return m, cmd
	}
	return m, nil
}

// --- Payment method keys ---

func (m CartModel) handlePayMethodKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.step = stepCart
		m.statusMsg = "Ready — Enter product code"
		return m, nil
	case "up", "ctrl+p":
		if m.payCursor > 0 {
			m.payCursor--
		}
		return m, nil
	case "down", "ctrl+n":
		if m.payCursor < len(paymentMethods)-1 {
			m.payCursor++
		}
		return m, nil
	case "enter":
		method := paymentMethods[m.payCursor]
		if method == "Cash" {
			m.cashInput.Focus()
			m.cashInput.SetValue("")
			m.step = stepCashEntry
			m.tenderedAmount = 0
			m.changeAmount = 0
		} else {
			m.saveSale(method, m.roundedTotal, 0, m.roundingDiff)
		}
		return m, nil
	}
	return m, nil
}

// --- Cash entry keys ---

func (m CartModel) handleCashEntryKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.step = stepPayMethod
		return m, nil
	case "enter":
		tendered := parsePaisa(m.cashInput.Value())
		if tendered < m.roundedTotal {
			m.statusMsg = "Insufficient amount"
			return m, nil
		}
		m.tenderedAmount = tendered
		m.changeAmount = tendered - m.roundedTotal
		return m.saveSale("cash", tendered, m.changeAmount, m.roundingDiff)
	}

	var cmd tea.Cmd
	m.cashInput, cmd = m.cashInput.Update(msg)
	m.tenderedAmount = parsePaisa(m.cashInput.Value())
	if m.tenderedAmount >= m.roundedTotal {
		m.changeAmount = m.tenderedAmount - m.roundedTotal
	} else {
		m.changeAmount = 0
	}
	return m, cmd
}

func (m CartModel) saveSale(method string, tendered, change, roundAdj int64) (tea.Model, tea.Cmd) {
	p := db.SaleParams{
		Items:              m.cart,
		PaymentMethod:      method,
		AmountTendered:     tendered,
		ChangeGiven:        change,
		RoundingAdjustment: roundAdj,
	}
	return m, func() tea.Msg {
		err := m.db.CreateSale(p)
		if err != nil {
			return errMsg{err}
		}
		return saleSavedMsg{}
	}
}

func (m CartModel) handleProductFound(product models.Product) (tea.Model, tea.Cmd) {
	for i := range m.cart {
		if m.cart[i].Product.Code == product.Code {
			m.cart[i].Quantity++
			m.statusMsg = fmt.Sprintf("Added %s — qty now %d", product.Name, m.cart[i].Quantity)
			m.searchInput.SetValue("")
			m.searchInput.Focus()
			m.inputFocused = true
			return m, nil
		}
	}
	m.cart = append(m.cart, models.LineItem{Product: product, Quantity: 1})
	m.statusMsg = fmt.Sprintf("Added %s — %s", product.Name, fmtPaisa(product.Price))
	m.searchInput.SetValue("")
	m.searchInput.Focus()
	m.inputFocused = true
	return m, nil
}

// --- Views ---

func (m CartModel) View() string {
	switch m.step {
	case stepCart:
		return m.viewCart()
	case stepPayMethod:
		return m.viewPayMethod()
	case stepCashEntry:
		return m.viewCashEntry()
	case stepDone:
		return m.viewDone()
	}
	return ""
}

func (m CartModel) viewCart() string {
	section := m.styleBorder()
	cw := m.cw()

	inputBox := section.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styleDim.Render("Product Code"),
			"",
			m.renderInput(),
		),
	)

	cartBox := section.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styleHeader.Render("Cart"),
			"",
			m.renderCart(),
		),
	)

	totalsBlock := ""
	if len(m.cart) > 0 {
		line := lipgloss.NewStyle().Foreground(lipgloss.Color("60")).Width(cw).Align(lipgloss.Center).Render(strings.Repeat("─", cw))
		totalBlock := m.styleCenter().Render(
			styleTotalAmt.Render(fmt.Sprintf("  TOTAL  %s  ", fmtPaisa(cartSum(m.cart)))),
		)
		totalsBlock = lipgloss.JoinVertical(lipgloss.Center, line, "", m.renderCartTotals(), totalBlock)
	}

	body := lipgloss.JoinVertical(lipgloss.Center,
		styleTitle.Render("till"), "",
		inputBox, "",
		cartBox, "",
		totalsBlock, "",
		styleDim.Render(" Ctrl+F:Scan  Ctrl+S:Pay  Ctrl+D:Remove  Ctrl+Q:Quit "), "",
		m.renderStatus(),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
}

func (m CartModel) viewPayMethod() string {
	var items []string
	items = append(items, styleHeader.Render("Select Payment Method"), "")
	for i, method := range paymentMethods {
		if i == m.payCursor {
			items = append(items, styleSel.Render(fmt.Sprintf("  > %s  ", method)))
		} else {
			items = append(items, fmt.Sprintf("    %s", method))
		}
	}
	items = append(items, "", styleDim.Render(" Esc:Back  Enter:Confirm "))

	methodList := lipgloss.JoinVertical(lipgloss.Left, items...)
	box := m.styleBorder().Render(methodList)

	totalLine := styleCenter(m.cw()).Render(fmtPaisa(m.originalTotal))
	dur := ""
	if m.roundingDiff > 0 {
		who := "for customer"
		if m.roundingForShop {
			who = "for shop"
		}
		dur = fmt.Sprintf("  (rounded %s — %s %s)", fmtPaisa(m.roundingDiff), who, fmtPaisa(m.roundedTotal))
	}

	body := lipgloss.JoinVertical(lipgloss.Center,
		styleTitle.Render("till"), "",
		totalLine, dur, "",
		box,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
}

func (m CartModel) viewCashEntry() string {
	entryBox := m.styleBorder().Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styleDim.Render("Enter amount received"),
			"",
			"  "+m.cashInput.View(),
		),
	)

	change := ""
	if m.tenderedAmount >= m.roundedTotal && m.tenderedAmount > 0 {
		change = fmt.Sprintf("  Change: %s", styleChange.Render(fmtPaisa(m.changeAmount)))
	} else if m.tenderedAmount > 0 {
		change = fmt.Sprintf("  Still due: %s", styleErr.Render(fmtPaisa(m.roundedTotal-m.tenderedAmount)))
	}

	if m.roundingDiff > 0 {
		who := "for customer"
		if m.roundingForShop {
			who = "for shop"
		}
		change += styleDim.Render(fmt.Sprintf("  (rounded %s %s)", fmtPaisa(m.roundingDiff), who))
	}

	body := lipgloss.JoinVertical(lipgloss.Center,
		styleTitle.Render("till"), "",
		styleHeader.Render(fmt.Sprintf("  Due: %s  ", fmtPaisa(m.roundedTotal))),
		"",
		entryBox, "",
		change,
		"",
		styleDim.Render(" Esc:Back  Enter:Confirm "),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
}

func (m CartModel) viewDone() string {
	sc := m.styleCenter()

	due := fmtPaisa(m.roundedTotal)
	tendered := fmtPaisa(m.tenderedAmount)
	change := fmtPaisa(m.changeAmount)

	details := fmt.Sprintf(
		"  %-20s %s\n  %-20s %s\n  %-20s %s",
		"Due", due,
		"Paid", tendered,
		"Change", change,
	)
	if m.roundingDiff > 0 {
		who := "(Customer gains)"
		if m.roundingForShop {
			who = "(Shop gains)"
		}
		details += fmt.Sprintf("\n  %-20s %s %s", "Rounding", fmtPaisa(m.roundingDiff), styleDim.Render(who))
	}

	body := lipgloss.JoinVertical(lipgloss.Center,
		styleTitle.Render("till"), "",
		sc.Render(styleHeader.Render("SALE COMPLETE")),
		"",
		m.styleBorder().Render(details),
		"",
		sc.Render(styleChange.Render(fmt.Sprintf("  CHANGE DUE: %s  ", change))),
		"",
		styleDim.Render("Thank you!"),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
}

// --- Render helpers ---

func (m CartModel) renderInput() string {
	if m.inputFocused {
		return m.searchInput.View()
	}
	return styleDim.Render("Ctrl+F to scan")
}

func (m CartModel) renderCart() string {
	var b strings.Builder
	if len(m.cart) == 0 {
		return styleDim.Render("(empty)")
	}
	nameW := m.cw() - 24
	if nameW < 24 {
		nameW = 24
	}
	for i, item := range m.cart {
		if i == m.cursor {
			line := fmt.Sprintf(" %-*s %5d  %s", nameW, item.Product.Name, item.Quantity, fmtPaisa(item.LineTotal()))
			bg := lipgloss.NewStyle().Background(lipgloss.Color("236")).Width(m.cw() - 6)
			b.WriteString(styleCursor.Render(">") + bg.Render(line) + "\n")
		} else {
			b.WriteString(fmt.Sprintf(" %-*s %5d  %s\n",
				nameW, item.Product.Name, item.Quantity, styleAmt.Render(fmtPaisa(item.LineTotal()))))
		}
	}
	return b.String()
}

func (m CartModel) renderCartTotals() string {
	var subtotal, tax int64
	for _, item := range m.cart {
		subtotal += item.LineTotal()
		tax += item.Tax()
	}
	labelW := m.cw() - 28
	if labelW < 20 {
		labelW = 20
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("  %-*s %8s\n", labelW, styleLabel.Render("Subtotal"), fmtPaisa(subtotal)))
	b.WriteString(fmt.Sprintf("  %-*s %8s\n", labelW, styleLabel.Render("Tax"), fmtPaisa(tax)))
	return b.String()
}

func (m CartModel) renderStatus() string {
	if m.statusMsg == "" {
		return ""
	}
	st := styleOK
	if strings.HasPrefix(m.statusMsg, "Error") || strings.HasPrefix(m.statusMsg, "Cart is empty") || strings.HasPrefix(m.statusMsg, "Insufficient") {
		st = styleErr
	}
	return st.Render(m.statusMsg)
}

// --- Utils ---

func cartSum(items []models.LineItem) int64 {
	var s int64
	for _, item := range items {
		s += item.LineTotal() + item.Tax()
	}
	return s
}

func parsePaisa(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	var taka int64
	var paisa int64
	n, _ := fmt.Sscanf(s, "%d.%d", &taka, &paisa)
	if n >= 1 {
		if n == 1 {
			return taka * 100
		}
		if paisa < 10 {
			paisa *= 10
		}
		return taka*100 + paisa
	}
	return 0
}

func styleCenter(w int) lipgloss.Style {
	return lipgloss.NewStyle().Width(w).Align(lipgloss.Center)
}

// --- Commands ---

func lookupProduct(database *db.DB, code string) tea.Cmd {
	return func() tea.Msg {
		p, err := database.GetProduct(code)
		if err != nil {
			return errMsg{err}
		}
		return productFoundMsg(p)
	}
}
