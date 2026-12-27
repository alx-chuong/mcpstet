package gate

import "strconv"

const (
	// LegacyVersion is the newest version of MCP that starts with initialize,
	// and ModernVersion the first one without it.
	LegacyVersion = "2025-11-25"
	ModernVersion = "2026-07-28"
	// Features are the ones Claude Code declares. Some servers list more tools
	// for a client that has them.
	Features = `{"roots":{"listChanged":true},"elicitation":{"form":{},"url":{}}}`
)

// ClientInfo says who is asking, with the version of this program.
func ClientInfo(version string) string {
	return `{"name":"mcpstet","version":` + strconv.Quote(version) + `}`
}

// Meta is what a request of [ModernVersion] carries in its parameters.
func Meta(version string) string {
	return `"_meta":{"io.modelcontextprotocol/protocolVersion":"` + ModernVersion + `","io.modelcontextprotocol/clientCapabilities":` + Features + `,"io.modelcontextprotocol/clientInfo":` + ClientInfo(version) + `}`
}
