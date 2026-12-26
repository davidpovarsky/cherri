#if os(iOS)
import UIKit

extension AppOpeningArt {
    /// The stems grow, the leaf opens, and two cherries hang from them and swing for a moment.
    static var cherri: Self {
        .init(plays: .onceAfterInstall, name: "Cherri",
              ink: .init { $0.userInterfaceStyle == .dark ? .init(opening: 0xf6b5b2) : .init(opening: 0x7d1512) },
              launch: .systemBackground, paper: [.systemBackground, .systemBackground], seconds: 1) { canvas in
            canvas.group(around: .init(x: 160, y: 45), { t in
                guard t > 0.45, t < 1 else { return .at() }
                return .at(turn: 9 * exp(-5 * openingPart(t, 0.5, 1)) * sin(openingPart(t, 0.45, 1) * 9))
            }) { branch in
                for (x, y, r, from) in [(165.0, 378.0, 98.0, 0.36), (340, 382, 100, 0.46)] {
                    branch.group(around: .init(x: x, y: y), { t in
                        let p = openingSpring(openingPart(t, from, from + 0.36))
                        return .at(y: -60 * (1 - p), scale: p)
                    }) { cherry in
                        cherry.fill(.disc(x, y, r), .radial([.init(opening: 0xf4605a), .init(opening: 0xd9211c), .init(opening: 0x8f1a1a)],
                                                            centre: .init(x: x - r * 0.3, y: y - r * 0.4), radius: r * 1.6))
                        cherry.fill(CGPath(ellipseIn: .init(x: x - 60, y: y - 58, width: 40, height: 26), transform: nil),
                                    .colour(.white.withAlphaComponent(0.5)), around: .init(x: x - 40, y: y - 45)) { _ in .at(turn: -40) }
                    }
                }
                let stem = AppOpeningCanvas.Fill.colour(.init(opening: 0x1f7a22))
                for path in ["M158 45C140 120 150 215 163 292", "M164 60C200 150 260 230 306 305"] {
                    branch.line(.svg(path), stem, width: 24) { openingEase(openingPart($0, 0, 0.4)) }
                }
                branch.group(around: .init(x: 157, y: 45), { .at(scale: openingSpring(openingPart($0, 0.22, 0.55))) }) { leaf in
                    leaf.fill(.svg("M157 45C270 50 330 80 370 165C290 185 190 185 157 45Z"), .colour(.init(opening: 0x2f8a2a)))
                    leaf.line(.svg("M165 52Q270 80 335 145"), .colour(.init(opening: 0x7fb764)), width: 4)
                }
            }
        }
    }
}

/// Only tells the opening what opened the app.
final class AppOpeningDelegate: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication, configurationForConnecting session: UISceneSession,
                     options: UIScene.ConnectionOptions) -> UISceneConfiguration {
        AppOpening.shared.connect(session, options)
    }
}
#endif
