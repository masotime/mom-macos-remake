// Command scan inventories the product's bitmap paths, including calls in
// nested UI closures. It classifies only syntactically proven HD guards.
// A shared call can be protected upstream, or draw HD art itself. Its owner
// and arguments remain visible for review in either case.
package main

import (
	"bytes"
	"encoding/csv"
	"flag"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	classic = 1
	high    = 2
	both    = classic | high
)

func expr(n ast.Node) string {
	var buf bytes.Buffer
	printer.Fprint(&buf, token.NewFileSet(), n)
	return strings.Join(strings.Fields(buf.String()), " ")
}

// possible returns the editions where an expression could take the given
// value. Unknown booleans deliberately include both.
func possible(n ast.Expr, want bool) int {
	switch v := n.(type) {
	case *ast.Ident:
		if v.Name == "true" && !want || v.Name == "false" && want {
			return 0
		}
	case *ast.UnaryExpr:
		if v.Op == token.NOT {
			return possible(v.X, !want)
		}
	case *ast.ParenExpr:
		return possible(v.X, want)
	case *ast.SelectorExpr:
		if id, ok := v.X.(*ast.Ident); ok && id.Name == "scale" && v.Sel.Name == "HD" {
			if want {
				return high
			}
			return classic
		}
	case *ast.BinaryExpr:
		l, r := possible(v.X, want), possible(v.Y, want)
		switch v.Op {
		case token.EQL, token.NEQ:
			if c, ok := v.Y.(*ast.Ident); ok && (c.Name == "true" || c.Name == "false") {
				return possible(v.X, want == ((v.Op == token.EQL) == (c.Name == "true")))
			}
		case token.LAND:
			if want {
				return l & r
			}
			return l | r
		case token.LOR:
			if want {
				return l | r
			}
			return l & r
		}
	}
	return both
}

func reaches(n ast.Stmt, modes int) int {
	switch s := n.(type) {
	case *ast.BlockStmt:
		for _, st := range s.List {
			modes = reaches(st, modes)
		}
	case *ast.IfStmt:
		return reaches(s.Body, modes&possible(s.Cond, true)) | reaches(s.Else, modes&possible(s.Cond, false))
	case *ast.ReturnStmt:
		return 0
	case *ast.BranchStmt:
		if s.Tok == token.BREAK || s.Tok == token.CONTINUE {
			return 0
		}
	}
	return modes
}

type visit struct {
	modes       int
	owner, path string
	set         *token.FileSet
	out         *csv.Writer
}

// Type arguments and redundant parentheses should not hide image reads.
func callee(fun ast.Expr) string {
	switch sel := fun.(type) {
	case *ast.SelectorExpr:
		return sel.Sel.Name
	case *ast.Ident:
		return sel.Name
	case *ast.IndexExpr:
		return callee(sel.X)
	case *ast.IndexListExpr:
		return callee(sel.X)
	case *ast.ParenExpr:
		return callee(sel.X)
	}
	return ""
}

func (v visit) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		return nil
	}
	switch s := n.(type) {
	case *ast.FuncDecl:
		v.owner = s.Name.Name
		if s.Recv != nil {
			v.owner = strings.TrimPrefix(expr(s.Recv.List[0].Type), "*") + "." + v.owner
		}
	case *ast.BlockStmt:
		for _, child := range s.List {
			ast.Walk(v, child)
			v.modes = reaches(child, v.modes)
		}
		return nil
	case *ast.IfStmt:
		if s.Init != nil {
			ast.Walk(v, s.Init)
		}
		ast.Walk(v, s.Cond)
		pass := v
		pass.modes &= possible(s.Cond, true)
		ast.Walk(pass, s.Body)
		if s.Else != nil {
			v.modes &= possible(s.Cond, false)
			ast.Walk(v, s.Else)
		}
		return nil
	case *ast.BinaryExpr:
		if s.Op == token.LAND || s.Op == token.LOR {
			ast.Walk(v, s.X)
			v.modes &= possible(s.X, s.Op == token.LAND)
			ast.Walk(v, s.Y)
			return nil
		}
	case *ast.CallExpr:
		call, tag := callee(s.Fun), ""
		fun := expr(s.Fun)
		switch call {
		case "DebugPrint", "DebugPrintAt":
			// Ebitengine's debug face is a fixed bitmap, independent of
			// both game archives and the scalable text/v2 renderer.
			tag = "debug type"
		case "GetShader", "NewShader", "LoadEdgeGlowShader", "LoadWarpShader", "LoadDropShadowShader", "LoadOutlineShader":
			tag = "shader"
		case "NewImage", "NewImageWithOptions":
			if !strings.HasPrefix(fun, "ebiten.") {
				return v
			}
			tag = "canvas"
		case "Draw", "DrawWithOptions", "DrawGame", "DrawFromLayer", "StandardDraw", "Drawer", "drawMapLayer", "drawHD", "DrawPanel", "FramePanel":
			if fun == "text.Draw" || fun == "text.DrawWithOptions" || fun == "text.DrawWithOptionsV2" {
				tag = "type"
			} else {
				tag = "dispatch"
			}
		case "Decode", "DecodeConfig":
			if !strings.HasPrefix(fun, "image.") && !strings.HasPrefix(fun, "png.") && !strings.HasPrefix(fun, "jpeg.") && !strings.HasPrefix(fun, "gif.") {
				return v
			}
			tag = "source"
		case "SubImage":
			tag = "region"
		case "MakeAnimation", "MakeRepeatAnimation", "MakeReverseAnimation":
			tag = "animation"
		case "readPainting", "FormationImage", "powerImage", "topicPicture", "HelpPicture", "RosterPortrait", "hudImage", "landscapeTexture":
			tag = "art"
		case "loadImage", "getRawImage", "getHalfPageImage", "getPageImage", "getMagicIcon", "getTreatyIcon", "fogImage",
			"generateImage", "readImage", "copyImage", "CreateCitizenIcons", "CreateResourceIcons":
			tag = "source"
		case "hdAtlas", "wizlabAnimation":
			tag = "dispatch"
		case "DrawScaled", "DrawImage", "DrawTriangles", "DrawTriangles32", "DrawTrianglesShader", "DrawTrianglesShader32",
			"DrawRectShader", "DrawDistortion", "drawDistortedImage", "DrawOutline", "DrawTextCursor", "DrawRect",
			"WritePixels", "ReplacePixels":
			tag = "draw"
		case "GetImage", "GetImages", "GetImagesTransform", "GetImageTransform", "ReadImages", "ReadImagesWithPalette", "ReadTerrainImages",
			"GetTileImage", "GetFogImage", "GetUnitOverworldImage", "GetUnitBackgroundImage", "GetCityImage", "LoadImage", "NewImageFromImage",
			"NewImageFromImageWithOptions", "SetImage", "SetImageFunc", "MakePaletteRotateAnimation", "ScaleImage", "GetWizardAnimal",
			"MakeMouseData", "GetMouseNormal", "GetMouseImages", "GetSingleImage", "ReadMouseImages", "readMousePics",
			"GetMouseArrow", "GetMouseAttack", "GetMouseCast", "GetMouseError", "GetMouseWait", "GetMouseMove", "GetMouseMagic",
			"GetWizardPortraitIndex", "GetPortraitLbxInfo", "impactFrames", "curseFrames", "spellFrames", "tagImpact", "createAura":
			tag = "source"
		case "RenderUnitViewImage", "RenderCombatUnit", "RenderCombatUnitGrey", "RenderCombatSemiInvisible", "RenderCombatImage",
			"RenderArtifactImage", "RenderArtifactBox", "RenderExperienceBadge", "RenderUnitAbilities", "DrawBooks", "DrawWall",
			"DrawMinimap", "DrawMinimap2", "DrawOverworld", "RenderCombatTile", "RenderUnitInfoStats", "DrawHealthBar", "DrawOutpost",
			"DrawOutpostGuard", "DrawFog", "DrawHighlightedTile", "DrawLayer1", "DrawLayer1_y", "DrawLayer2", "DrawLayer2Internal", "DrawTileLayer2",
			"RenderArmorStats", "RenderHitpointsStats", "RenderMeleeStats", "RenderRangedStats", "RenderResistanceStats", "RenderUnitInfo",
			"RenderUnitInfoBuild", "RenderUnitInfoNormal", "RenderTooltip", "DrawBuildingNotice", "ShowBanishAnimation":
			tag = "helper"
		case "Print", "PrintRight", "PrintCenter", "PrintOptions", "PrintWrap", "PrintWrapCenter", "RenderWrapped", "PrintDropShadow",
			"PrintOutline", "doPrint", "getGlyphImage", "MakeGPUSpriteMap", "MakeGPUSpriteMapWithPalette", "MakeOptimizedFont",
			"MakeOptimizedFontWithPalette", "ReadFont", "ReadFonts":
			if exp := expr(s.Fun); strings.HasPrefix(exp, "log.") || strings.HasPrefix(exp, "fmt.") {
				return v
			}
			tag = "type"
		case "Image", "Icon", "UnitPortrait", "PortraitFor", "Portrait", "Artwork", "Emblem", "Relic", "Heirloom", "Badge", "Charm",
			"Symbol", "Vision", "Arrival", "Familiar", "Circle", "Orb", "Cover", "CoverPixels", "Pointer", "Atmosphere", "Motes", "Scene",
			"Illustration", "Power", "Banner", "Terrain", "Scenery", "DrawHDPanel", "DrawHDHelpPanel", "DrawHDButton",
			"DrawHDItem", "DrawHDUnitPanel", "DrawHDUnitPortrait", "DrawHDMessage", "DrawHDHeader", "paint", "mapBadge", "badge", "unitPortrait":
			if !strings.HasPrefix(fun, "skin.") && !strings.HasPrefix(fun, "hdart.") && !strings.Contains(v.path, "/skin/") && !strings.Contains(call, "HD") && !strings.Contains(v.path, "/game/hd_") && !strings.Contains(v.path, "/game/game.go") && call != "unitPortrait" {
				return v
			}
			tag = "art"
		default:
			if strings.HasPrefix(fun, "vector.") {
				tag = "vector"
				break
			}
			if strings.HasPrefix(strings.ToLower(call), "draw") || (strings.HasPrefix(strings.ToLower(call), "render") && !strings.HasPrefix(v.path, "lib/meltysynth/") && !strings.HasPrefix(v.path, "game/magic/music/")) {
				tag = "dispatch"
				break
			}
			// Shared sheet loaders, named atlas bindings and explicit reads
			// from a graphical embed.FS. Do not classify disk save I/O as art.
			switch call {
			case "ReadFile", "Read", "sheet", "portraitSheet", "painting", "atlas", "loadSheet", "readMeadow", "readGuardSheet", "battlefield":
				if (call != "Read" && call != "ReadFile") || strings.Contains(v.path, "/hdart/") || strings.Contains(v.path, "/skin/") || strings.Contains(v.path, "/hd_") || strings.HasPrefix(fun, "hdart.") {
					tag = "paint"
					break
				}
			}
			if tag != "" {
				break
			}
			if !strings.HasPrefix(fun, "skin.") && !strings.HasPrefix(fun, "hdart.") {
				return v
			}
			tag = "art"
		}
		mode := [4]string{"dead", "classic", "hd", "shared"}[v.modes]
		args := make([]string, 0, len(s.Args))
		for _, a := range s.Args {
			if _, ok := a.(*ast.FuncLit); ok {
				args = append(args, "callback")
				continue
			}
			args = append(args, expr(a))
		}
		row := []string{v.path, strconv.Itoa(v.set.Position(s.Pos()).Line), v.owner, mode, tag, expr(s.Fun), strings.Join(args, ", "), strconv.Itoa(v.set.Position(s.Pos()).Column)}
		if err := v.out.Write(row); err != nil {
			panic(err)
		}
	}
	return v
}
func main() {
	root := flag.String("root", ".", "repository or preserved source root")
	flag.Parse()
	w := csv.NewWriter(os.Stdout)
	w.Comma = '\t'
	if err := w.Write([]string{"File", "Line", "Owner", "Guard", "Operation", "Call", "Arguments", "Column"}); err != nil {
		panic(err)
	}
	set := token.NewFileSet()
	for _, tree := range []string{"game/magic", "lib", "data"} {
		err := filepath.WalkDir(filepath.Join(*root, tree), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(set, path, nil, 0)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(*root, path)
			if err != nil {
				return err
			}
			ast.Walk(visit{both, "init", filepath.ToSlash(rel), set, w}, file)
			return nil
		})
		if err != nil {
			panic(err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		panic(err)
	}
}
