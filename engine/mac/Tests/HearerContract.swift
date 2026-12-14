import AVFoundation
import Foundation

@main
struct HearerContract {
    static func main() {
        let chunk = Hearer.chunk
        let step = Double(chunk) / Hearer.rate
        for pause in [1.2, 3.0, 3600.0, 86400.0] {
            var now = 0.0
            var events: [WireEvent] = []
            let h = Hearer(app: nil, vad: nil, file: nil,
                           now: { now }, emit: { events.append($0) })
            let buffer = AVAudioPCMBuffer(pcmFormat: h.format, frameCapacity: AVAudioFrameCount(chunk + 100))!
            buffer.frameLength = AVAudioFrameCount(chunk + 100)
            buffer.int16ChannelData![0].update(repeating: 123, count: chunk + 100)
            h.feed(buffer)
            precondition(h.sent == Int64(chunk) && h.pending.count == 100)
            now = 0.2
            h.fillSilence()
            precondition(events.count == 1, "filled while the source was still active")

            now = pause
            h.fillSilence()
            if pause == 1.2 {
                let want = Int64(1.2 * Hearer.rate) / Int64(chunk) * Int64(chunk)
                precondition(h.sent == want, "ordinary pauses must keep their duration")
            } else {
                precondition(h.sent <= Int64(chunk + 100) + 32_000, "replayed the whole silence gap")
            }
            let before = h.sent
            now += step
            h.fillSilence()
            precondition(h.sent - before == Int64(chunk), "the next tick still caught up")
            for (i, event) in events.enumerated() {
                precondition(event.type == "audio" && event.t == ms(Double(i * chunk) / Hearer.rate),
                             "the emitted audio clock jumped")
                precondition(Data(base64Encoded: event.pcm!)!.count == 2 * chunk)
            }
            let next = Data(base64Encoded: events[1].pcm!)!
            let retained = Data((0..<100).flatMap { _ in [UInt8(123), 0] })
            precondition(next.prefix(200) == retained)
            precondition(next.dropFirst(200).allSatisfy { $0 == 0 })
        }
        print("Swift hearer contract passed")
    }
}
