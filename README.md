# Engine Firing Order & Crankshaft Acoustics (Go Library + CLI + MCP Server)

Zero-dependency Go package, Node.js CLI, and stdio MCP server for computing internal-combustion engine primary firing pulse frequencies, harmonic orders, and 6-speed wheel-speed mappings across nine classic and exotic automotive architectures.

Built as the open-source acoustic reference companion to **[RevDyno](https://carenginesimulator.com/)** — a free browser car engine sound simulator powered by MIT `open-engine-sim` multi-RPM thermodynamic audio banks and Web Audio spatial acoustics (Tunnel, Underground Garage, Canyon, and Dyno Room).

## Interactive Browser Demos

- **[RevDyno Online Car Engine Simulator](https://carenginesimulator.com/)** — Full interactive dyno stage with 9 engines, 6-speed auto/manual gearbox, induction & exhaust tuning, and over-rev thermal stress
- **[V8 Engine Sound Simulator](https://carenginesimulator.com/v8-engine-simulator)** — Compare 90° Cross-Plane V8 (`1-5-4-2-6-3-7-8`) vs 180° Flat-Plane V8 (`1-5-3-7-4-8-2-6`)
- **[V10 Engine Simulator](https://carenginesimulator.com/v10-engine-simulator)** — 5.2L odd-firing 5th-order shriek (`1-6-5-10-2-7-3-8-4-9`)
- **[V12 Engine Simulator](https://carenginesimulator.com/v12-engine-simulator)** — 6.5L 60° naturally aspirated crescendo (`1-7-5-11-3-9-6-12-2-8-4-10`)
- **[4-Rotor Wankel Rotary Simulator](https://carenginesimulator.com/rotary-engine-simulator)** — 10,500 RPM peripheral-port rotary scream
- **[Firing Order & Acoustics Guide](https://carenginesimulator.com/firing-order-guide)** — Crankshaft geometry, exhaust pulse spacing, and harmonic order breakdown
- **[9-Engine Instant Soundboard](https://carenginesimulator.com/car-sound-simulator)** & **[Daily Engine Sound Quiz](https://carenginesimulator.com/engine-sound-quiz)**

## Quick Usage

### Go Package (`pkg.go.dev`)

```go
package main

import (
	"fmt"
	acoustics "github.com/naive-one/engine-firing-order-acoustics"
)

func main() {
	v8, _ := acoustics.FindEngine("crossplane-v8")
	fmt.Println("Primary firing Hz at 6000 RPM:", acoustics.PrimaryFiringHz(v8, 6000))
	fmt.Println("1st-gear redline MPH:", acoustics.WheelSpeedMph(v8, 1, v8.RedlineRPM))
}
```

### Node CLI & MCP Server

```bash
node cli.mjs list
node cli.mjs calc crossplane-v8 7200 1
node mcp-server.mjs
```

## Documentation & Reference Mirrors

- [GitHub Pages Reference](https://naive-one.github.io/engine-firing-order-acoustics/)
- [Read the Docs Engineering Documentation](https://engine-firing-order-acoustics.readthedocs.io/en/latest/)
- [Go Package Docs on pkg.go.dev](https://pkg.go.dev/github.com/naive-one/engine-firing-order-acoustics)
- [Socket.dev Go Package Profile](https://socket.dev/go/package/github.com/naive-one/engine-firing-order-acoustics)
- [Crankshaft Geometry & Engine Sound Notes (Blogger)](https://revdynoacoustics.blogspot.com/2026/12/cross-plane-vs-flat-plane-v8-v10-v12-4.html)
- [Browser Engine Acoustics Engineering Notes (Mataroa)](https://revdyno.mataroa.blog/blog/designing-real-time-browser-car-engine-acoustics-firing-orders-spatial-reverb-over-rev-physics/)
- [Crankshaft Acoustics Quick Reference on Telegraph](https://telegra.ph/Car-Engine-Firing-Orders--Crankshaft-Acoustics-Reference-V8-V10-V12-Rotary--Boxer-12-26)
- [RevDyno on Indie Hackers](https://www.indiehackers.com/product/revdyno)
- [WebsiteLaunches Listing](https://websitelaunches.com/site/carenginesimulator.com)

- [Glama MCP Server Directory](https://glama.ai/mcp/servers/naive-one/engine-firing-order-acoustics)
- [MCPServers.org Listing](https://mcpservers.org/servers/naive-one/engine-firing-order-acoustics)
- [RevDyno on DevHunt](https://devhunt.org/tool/revdyno)

## License

MIT License — see [LICENSE](./LICENSE).
