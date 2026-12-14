// Optional helper for check_bundle.py. Launch a separate copy of the actual
// app through Launch Services without taking focus or using the player's saves.
import AppKit
import Foundation

let args = CommandLine.arguments
guard args.count >= 6, let duration = Double(args[3]), duration > 0 else {
    fatalError("Expected app path, temporary HOME, seconds, log marker and game arguments")
}
let app = URL(fileURLWithPath: args[1]).standardizedFileURL
let workspace = NSWorkspace.shared
let originalPIDs = Set(workspace.runningApplications.map { $0.processIdentifier })

func waitForEvents(_ interval: TimeInterval) {
    RunLoop.main.run(until: Date(timeIntervalSinceNow: interval))
}

func checkLaunch() -> Bool {
    let settings = NSWorkspace.OpenConfiguration()
    settings.activates = false
    settings.hides = true
    settings.createsNewApplicationInstance = true
    settings.addsToRecentItems = false
    settings.arguments = Array(args.dropFirst(5))
    settings.environment = ["HOME": args[2], "TMPDIR": args[2]]

    var launched: NSRunningApplication?
    var ready = false
    workspace.openApplication(at: app, configuration: settings) { process, error in
        if let error { print("Launch failed", error) }
        launched = process
        ready = true
    }
    let timeout = Date(timeIntervalSinceNow: 15)
    while !ready && Date() < timeout { waitForEvents(0.1) }
    guard let child = launched, child.bundleURL?.path == app.path,
          !originalPIDs.contains(child.processIdentifier) else {
        print("No new instance of the specified app")
        return false
    }
    defer {
        if !child.isTerminated { child.terminate() }
        for _ in 1...35 where !child.isTerminated { waitForEvents(0.2) }
        if !child.isTerminated { child.forceTerminate() }
    }
    let log = URL(fileURLWithPath: args[2]).appendingPathComponent("Library/Application Support/Master of Magic HD/Latest.log")
    let end = Date(timeIntervalSinceNow: duration)
    var reached: Date?
    while Date() < end {
        if child.isTerminated {
            print("App exited before the end of the check")
            return false
        }
        if !child.isHidden { child.hide() }
        if let reached {
            if Date().timeIntervalSince(reached) >= 3 { return true }
        } else if let text = try? String(contentsOf: log, encoding: .utf8), text.contains(args[4]) {
            reached = Date()
        }
        waitForEvents(0.1)
    }
    print("Timed out waiting for \(args[4])")
    return false
}

exit(checkLaunch() ? 0 : 1)
