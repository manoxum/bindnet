package com.bindnet.node.core.control.picture

import com.bindnet.node.core.control.MediaPacket

/** Unidades de uma imagem H.264 em Annex B (separadas por 00 00 01). */
object AnnexB {
    private const val SPS = 7
    private const val PPS = 8

    /** SPS e PPS de uma imagem-chave, com o prefixo que o MediaCodec espera; null se faltarem. */
    fun parameterSets(packet: MediaPacket): Pair<ByteArray, ByteArray>? {
        val units = units(packet)
        val sps = units.firstOrNull { it.kind == SPS } ?: return null
        val pps = units.firstOrNull { it.kind == PPS } ?: return null
        return packet.unit(sps) to packet.unit(pps)
    }

    private class Nal(val kind: Int, val from: Int, val to: Int)

    private fun MediaPacket.unit(unit: Nal) = byteArrayOf(0, 0, 0, 1) + data.copyOfRange(unit.from, unit.to)

    private fun units(packet: MediaPacket): List<Nal> {
        val data = packet.data
        val starts = mutableListOf<Int>()
        var at = packet.offset
        while (at + 3 < data.size) {
            if (data[at] == ZERO && data[at + 1] == ZERO && data[at + 2] == ONE) {
                starts += at + 3
                at += 3
            } else at++
        }
        return starts.mapIndexed { index, start ->
            var end = starts.getOrNull(index + 1)?.minus(3) ?: data.size
            // Os zeros antes do prefixo seguinte são dele ou enchimento.
            while (end > start + 1 && data[end - 1] == ZERO) end--
            Nal(data[start].toInt() and 0x1f, start, end)
        }
    }

    private const val ZERO: Byte = 0
    private const val ONE: Byte = 1
}
