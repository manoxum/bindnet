package com.bindnet.node.core.proxy

import java.io.InputStream
import java.io.OutputStream
import java.util.concurrent.atomic.AtomicLong

internal fun pump(input: InputStream, output: OutputStream, counter: AtomicLong? = null) {
    val buffer = ByteArray(16 * 1024)
    while (true) {
        val read = input.read(buffer)
        if (read < 0) return
        output.write(buffer, 0, read)
        output.flush()
        counter?.addAndGet(read.toLong())
    }
}

internal class CountingOutput(private val target: OutputStream, private val counter: AtomicLong) : OutputStream() {
    override fun write(byte: Int) {
        target.write(byte)
        counter.incrementAndGet()
    }

    override fun write(bytes: ByteArray, offset: Int, length: Int) {
        target.write(bytes, offset, length)
        counter.addAndGet(length.toLong())
    }

    override fun flush() = target.flush()
}
