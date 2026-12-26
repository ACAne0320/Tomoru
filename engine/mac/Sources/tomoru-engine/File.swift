import AVFoundation
import Foundation

protocol AudioSource: AnyObject {
    func start(app: String?) throws
}

struct MicDenied: Error, CustomStringConvertible {
    let description: String
}

final class MicCapture: AudioSource {
    let onBuffer: (AVAudioPCMBuffer) -> Void
    let engine = AVAudioEngine()
    var format: AVAudioFormat!
    var frames = 0, peak: Float = 0, lastReport = Date()

    init(onBuffer: @escaping (AVAudioPCMBuffer) -> Void) { self.onBuffer = onBuffer }

    func start(app _: String?) throws {
        if micAccess() == "unknown" { _ = requestMicAccess() }
        if micAccess() != "granted" {
            throw MicDenied(description: "Microphone is off for this app")
        }
        let input = engine.inputNode
        format = input.inputFormat(forBus: 0)
        guard format.sampleRate > 0, format.channelCount > 0 else {
            throw CaptureError(description: "no microphone to hear")
        }
        input.installTap(onBus: 0, bufferSize: 1024, format: format) { [weak self] pcm, _ in
            guard let self else { return }
            self.report(pcm)
            self.onBuffer(pcm)
        }
        do {
            engine.prepare()
            try engine.start()
        } catch {
            input.removeTap(onBus: 0)
            if micAccess() == "denied" {
                throw MicDenied(description: "Microphone is off for this app")
            }
            throw CaptureError(description: "start the microphone: \(error)")
        }
        log("microphone \(format.sampleRate) Hz, \(format.channelCount) ch")
    }

    func stop() {
        engine.inputNode.removeTap(onBus: 0)
        engine.stop()
    }

    func report(_ pcm: AVAudioPCMBuffer) {
        if let ch = pcm.floatChannelData?[0] {
            for i in 0..<Int(pcm.frameLength) { peak = max(peak, abs(ch[i])) }
        }
        frames += Int(pcm.frameLength)
        if Date().timeIntervalSince(lastReport) >= 30 {
            log(String(format: "microphone: %.1f s of audio, peak %.4f", Double(frames) / format.sampleRate, peak))
            frames = 0; peak = 0; lastReport = Date()
        }
    }
}

extension TapCapture: AudioSource {}

final class FileCapture: AudioSource {
    let url: URL
    let onBuffer: (AVAudioPCMBuffer) -> Void
    let queue = DispatchQueue(label: "capture.file")
    var file: AVAudioFile!
    var timer: DispatchSourceTimer?
    var started = Date()
    var delivered: AVAudioFramePosition = 0

    init(url: URL, onBuffer: @escaping (AVAudioPCMBuffer) -> Void) {
        self.url = url
        self.onBuffer = onBuffer
    }

    func start(app _: String?) throws {
        file = try AVAudioFile(forReading: url)
        let rate = file.processingFormat.sampleRate
        log("file \(url.lastPathComponent): \(Double(file.length) / rate) s at \(rate) Hz")
        started = Date()
        let t = DispatchSource.makeTimerSource(queue: queue)
        t.schedule(deadline: .now(), repeating: 0.1)
        t.setEventHandler { [weak self] in self?.tick() }
        t.resume()
        timer = t
    }

    func tick() {
        let format = file.processingFormat
        let due = AVAudioFramePosition(Date().timeIntervalSince(started) * format.sampleRate)
        while delivered < due {
            let n = AVAudioFrameCount(min(due - delivered, AVAudioFramePosition(format.sampleRate / 10)))
            guard let buf = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: n) else { return }
            if file.framePosition < file.length {
                do { try file.read(into: buf, frameCount: n) } catch { fail("capture-failed", "read \(url.path): \(error)") }
            }
            if buf.frameLength < n {
                let have = Int(buf.frameLength)
                buf.frameLength = n
                for ch in 0..<Int(format.channelCount) {
                    buf.floatChannelData?[ch].advanced(by: have).update(repeating: 0, count: Int(n) - have)
                }
            }
            delivered += AVAudioFramePosition(n)
            onBuffer(buf)
        }
    }
}

func makeSource(file: String?, mic: Bool, onBuffer: @escaping (AVAudioPCMBuffer) -> Void) -> AudioSource {
    if mic {
        return MicCapture(onBuffer: onBuffer)
    }
    if let file {
        return FileCapture(url: URL(fileURLWithPath: file), onBuffer: onBuffer)
    }
    if audioAccess() == "denied" {
        fail("no-permission", "System Audio Recording is off for this app")
    }
    return TapCapture(onBuffer: onBuffer)
}
