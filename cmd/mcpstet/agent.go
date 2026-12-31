package main

import (
	"errors"
	"slices"

	"github.com/alx-chuong/mcpstet/internal/clients"
	"github.com/alx-chuong/mcpstet/internal/display"
)

// The two commands for the tools of the user's AI agent.
const (
	agentCommand = "agent "
	agentOn      = agentCommand + "on"
	agentOff     = agentCommand + "off"
)

// agentOn adds MCPstet's own server to the settings of the apps, after asking.
func (a app) agentOn(c computer, in guardInput) (int, error) {
	program, err := a.lasting()
	if err != nil {
		return 0, failed(err)
	}
	if err := a.confirm.ready(); err != nil {
		return 0, failed(err)
	}
	code := a.unreadable(c.problems)
	if a.noneFound(c) {
		return code, nil
	}
	// The Code tab of Claude Desktop would use the entry of Claude Desktop, and
	// then the question about a review never shows.
	inCode := in.app == "" && slices.ContainsFunc(c.settings, func(s *clients.Settings) bool {
		return s.App == clients.ClaudeCode && s.TakesAgent() && s.CheckAgent() == nil
	})
	var chosen []*clients.Settings
	on := false
	for _, s := range c.settings {
		if !s.TakesAgent() {
			continue
		}
		if inCode && s.App == clients.ClaudeDesktop {
			if s.Agent != nil {
				a.say("Claude Desktop has these tools too, so its Code tab cannot ask you to open a\nreview. To change that, run mcpstet guard agent off --app claude-desktop.\n\n")
			} else {
				a.say("Claude Desktop is left out, because its Code tab could then not ask you to open\na review. Its chat goes without these tools. To add them there all the same, run\nmcpstet guard agent on --app claude-desktop.\n\n")
			}
			continue
		}
		err := s.CheckAgent()
		switch {
		case err != nil:
			code = a.unreadable([]clients.Problem{{App: s.App, File: s.File, Err: err}})
		case s.Agent != nil && s.Agent.Program == program && s.Agent.Text == in.text:
			on = true
		default:
			chosen = append(chosen, s)
		}
	}
	if len(chosen) == 0 {
		if on {
			a.say("Nothing to do: the tools for your AI are on already.\n")
		} else {
			a.say("Nothing to do: there are no settings that MCPstet can change.\n")
		}
		return code, nil
	}
	a.say("MCPstet adds a small server called mcpstet to these settings:\n\n")
	for _, s := range chosen {
		a.say("  %-16s %s\n", display.Line(s.Title), display.Line(s.File))
	}
	a.say("\nYour AI can then ask what is waiting or frozen and why. It can ask you to\nopen the review in your browser. It cannot approve anything.\n")
	if in.text {
		a.say("\nWith --text it can also read new texts in full before you have approved them.\nThis is a risk: such a text can hold orders to your AI, and keeping those away\nfrom it is what the guard is for. MCPstet marks the texts as untrusted, but that\ndoes not stop an attack that is made for it.\n")
	} else {
		a.say("It gets names and fixed words, and no other new text of a server.\n")
	}
	a.say("\nA yes opens the page and approves nothing. In Claude Code a hook can say yes\nfor you. If you let your AI control your browser, do not turn this on. It could\napprove changes there. Changes marked Needs you still take a terminal.\n\n")
	if err := a.goOn("stopped; nothing was written"); err != nil {
		return 0, err
	}
	var changed []clients.App
	for _, s := range chosen {
		if err := s.AddAgent(program, in.text); err != nil {
			code = a.oneFailed(s.Title, failed(err), code)
			continue
		}
		if !slices.Contains(changed, s.App) {
			changed = append(changed, s.App)
		}
	}
	for _, app := range changed {
		if app == clients.ClaudeCode {
			a.say("To use it, start Claude Code again.\n")
			continue
		}
		a.say("To use it, %s\n", restart(app))
	}
	return code, nil
}

// agentOff takes MCPstet's own server away again.
func (a app) agentOff(c computer) (int, error) {
	code := a.unreadable(c.problems)
	found, done := false, false
	for _, s := range c.settings {
		if s.Agent == nil {
			continue
		}
		found = true
		if err := s.RemoveAgent(); err != nil {
			code = a.oneFailed(s.Title, failed(err), code)
			continue
		}
		done = true
		a.say("%s no longer has the tools for your AI.\n", display.Line(s.Title))
	}
	if !found {
		a.say("Nothing to do: the tools for your AI are not on.\n")
	}
	if done {
		a.say("The change takes effect when you start the app again.\n")
	}
	return code, nil
}

// sayAgent is the line of guard status about MCPstet's own server.
func (a app) sayAgent(agent clients.Agent) {
	state, more := "on", ""
	switch {
	case !exists(agent.Program):
		state, more = "cannot start", "because "+agent.Program+" is gone; run mcpstet guard agent on"
	case agent.Text:
		more = "it can read new texts before you have approved them"
	}
	a.say("  %-16s  tools for your AI\n", state)
	if more != "" {
		a.say("%20s%s\n", "", display.Line(more))
	}
}

// mcpInput reads the arguments that guard agent on wrote.
func mcpInput(args []string) (clients.Agent, error) {
	own, ok := clients.ParseAgent(args)
	if !ok {
		return own, errors.New("mcp is started by your app; run mcpstet guard agent on to set it up")
	}
	return own, nil
}
