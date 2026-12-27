package com.bindnet.node.core.portal

import kotlinx.serialization.Serializable

/** Portal do hotspot para este celular (services/backend/internal/mobileportal). */
@Serializable
data class PortalView(
    /** false: o celular não está no Wi-Fi do computador. */
    val connected: Boolean = false,
    val me: PortalAccount? = null,
    val messages: List<PortalMessage> = emptyList(),
    val history: List<PortalMovement> = emptyList(),
)

@Serializable
data class PortalAccount(
    val mac: String = "",
    val alias: String = "",
    val profileName: String = "",
    val blocked: Boolean = false,
    val limitType: String = "unlimited",
    val blockedByCredit: Boolean = false,
    val balanceBytes: Long = 0,
    val quotaPeriods: List<PortalQuota> = emptyList(),
)

@Serializable
data class PortalQuota(
    val periodType: String,
    val quotaBytes: Long,
    val downloadBytes: Long = 0,
    val uploadBytes: Long = 0,
    val blocked: Boolean = false,
) {
    val usedBytes: Long get() = downloadBytes + uploadBytes
}

@Serializable
data class PortalMessage(val id: String, val title: String = "", val body: String = "", val urgent: Boolean = false)

@Serializable
data class PortalMovement(val entryType: String, val amountBytes: Long, val createdAt: String)

@Serializable
data class VoucherRequest(val code: String)

@Serializable
data class ReadRequest(val id: String)

/** O que um QR lido no portal quer dizer. */
sealed interface PortalCode {
    data class Voucher(val code: String) : PortalCode

    /** Caixa de receção de ficheiros do computador: abre no navegador. */
    data class DropBox(val url: String) : PortalCode

    companion object {
        private val dropBox = Regex("^https?://[a-zA-Z0-9.-]+(:\\d+)?/enviar/[A-Za-z0-9_-]+/?$")
        private val voucher = Regex("^[A-Z0-9]{4}(-[A-Z0-9]{4}){2}$")

        fun parse(text: String): PortalCode? {
            val value = text.trim()
            if (dropBox.matches(value)) return DropBox(value)
            val letters = value.uppercase().filterNot { it == '-' || it.isWhitespace() }
            val code = letters.chunked(4).joinToString("-")
            return if (voucher.matches(code)) Voucher(code) else null
        }
    }
}
