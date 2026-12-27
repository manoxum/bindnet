package com.bindnet.node.core.vpn

import java.io.BufferedOutputStream
import java.util.concurrent.BlockingQueue
import java.util.concurrent.TimeUnit

private const val PING_NS = 15_000_000_000L

/** Envia a fila e os pings enquanto o canal for o atual. */
internal fun writeFrames(output: BufferedOutputStream, outgoing: BlockingQueue<ByteArray>, traffic: Traffic, current: () -> Boolean) {
    var lastPing = 0L
    while (current()) {
        val now = System.nanoTime()
        if (now - lastPing > PING_NS) {
            output.write(VpnFrame.ping(now))
            lastPing = now
        }
        val frame = outgoing.poll()
        if (frame == null) {
            output.flush()
            outgoing.poll(PING_NS / 4, TimeUnit.NANOSECONDS)?.let { send(output, it, traffic) }
        } else {
            send(output, frame, traffic)
        }
    }
}

private fun send(output: BufferedOutputStream, frame: ByteArray, traffic: Traffic) {
    output.write(frame)
    traffic.sent.addAndGet(frame.size.toLong())
}
