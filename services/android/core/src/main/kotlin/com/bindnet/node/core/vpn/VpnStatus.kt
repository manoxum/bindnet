package com.bindnet.node.core.vpn

import java.util.concurrent.atomic.AtomicLong

/** Bytes trocados com o computador desde que o túnel abriu. */
class Traffic {
    val sent = AtomicLong()
    val received = AtomicLong()
}

/** Estado do canal; ready = já há saída para a internet pelo servidor. */
data class VpnStatus(
    val ready: Boolean = false,
    val country: String = "",
    val exitIp: String = "",
    val error: String = "",
    val channel: String = "",
    val roundTripMs: Long? = null,
)
