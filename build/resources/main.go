package main

import (
	"image"
	"image/png"
	"log"
	"os"

	"github.com/nfnt/resize"
	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly manifestVersion="1.0" xmlns="urn:schemas-microsoft-com:asm.v1" xmlns:asmv3="urn:schemas-microsoft-com:asm.v3">
  <assemblyIdentity type="win32" name="iscud.LagGo" version="1.0.0.0" processorArchitecture="*"/>
  <dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency>
  <asmv3:application><asmv3:windowsSettings>
    <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
    <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">permonitorv2,permonitor</dpiAwareness>
  </asmv3:windowsSettings></asmv3:application>
</assembly>`

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func load(name string) image.Image {
	f, err := os.Open(name)
	check(err)
	defer f.Close()
	img, err := png.Decode(f)
	check(err)
	return img
}

func main() {
	release := os.Args[1]
	full, small := load("build/appicon.png"), load("build/appicon-small.png")
	var sizes []image.Image
	for _, n := range []uint{256, 128, 64, 48, 40} {
		sizes = append(sizes, resize.Resize(n, n, full, resize.Lanczos3))
	}
	for _, n := range []uint{32, 24, 20, 16} {
		sizes = append(sizes, resize.Resize(n, n, small, resize.Lanczos3))
	}
	icon, err := winres.NewIconFromImages(sizes)
	check(err)
	check(err)
	out, err := os.Create("build/icon.ico")
	check(err)
	check(icon.SaveICO(out))
	check(out.Close())

	var rs winres.ResourceSet
	check(rs.SetIcon(winres.RT_ICON, icon))
	m, err := winres.AppManifestFromXML([]byte(manifest))
	check(err)
	rs.SetManifest(m)
	var v version.Info
	v.SetFileVersion(release)
	v.SetProductVersion(release)
	for key, value := range map[string]string{
		version.CompanyName: "iscud", version.ProductName: "LagGo", version.FileDescription: "LagGo",
		version.LegalCopyright: "Copyright © 2026 iscud", version.OriginalFilename: "LagGo.exe",
		version.ProductVersion: release, version.FileVersion: release,
	} {
		check(v.Set(version.LangDefault, key, value))
	}
	rs.SetVersionInfo(v)
	syso, err := os.Create("laggo_windows_amd64.syso")
	check(err)
	check(rs.WriteObject(syso, winres.ArchAMD64))
	check(syso.Close())
}
