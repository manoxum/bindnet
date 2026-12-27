package com.bindnet.node.ui.control

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import com.bindnet.node.control.ControlCenter
import com.bindnet.node.core.control.ControlAgreement
import com.bindnet.node.core.control.Session
import com.bindnet.node.core.control.requestDisplay
import com.bindnet.node.core.pairing.request
import com.bindnet.node.model.choose
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.PrimaryButton
import com.bindnet.node.ui.design.SecondaryButton
import com.bindnet.node.ui.files.FileSwitch

private val durations = listOf(15 to "15 min", 60 to "1 h", 480 to "8 h", 1440 to "1 dia", 0 to "Sem prazo")

/** A sessão de controle remoto, conforme o estado do acordo. */
@Composable
fun ControlPanels(center: ControlCenter, agreement: ControlAgreement, busy: Boolean, open: (monitor: Boolean) -> Unit) {
    val end = { center.end(Session.CONTROL) }
    when {
        agreement.controls() -> Panel {
            PanelHeader(Icons.Mouse, "Controle ativo", "${if (agreement.screen) "Rato, teclado, ecrã e som" else "Rato e teclado"} · ${remaining(agreement)}")
            PrimaryButton("Controlar", Icons.Mouse) { open(false) }
            Note("O computador precisa do programa Bindnet aberto, com a sessão iniciada, e de estar na mesma rede ou ligado por cabo.")
            EndButton("Encerrar o controle", busy, end)
        }
        agreement.pending -> PendingPanel(agreement, busy, end)
        else -> {
            // O computador controla este celular: pode também usá-lo como monitor.
            if (agreement.active()) Panel {
                PanelHeader(Icons.Monitor, "Monitor extra", "O computador controla este celular. ${remaining(agreement)}.")
                PrimaryButton("Abrir como monitor", Icons.Monitor) { open(false) }
                EndButton("Encerrar o controle", busy, end)
            }
            ControlRequest(center, agreement, busy)
        }
    }
}

/** A sessão de ecrã externo: este celular só mostra, não controla. */
@Composable
fun DisplayPanels(center: ControlCenter, agreement: ControlAgreement, busy: Boolean, open: (monitor: Boolean) -> Unit) {
    val end = { center.end(Session.DISPLAY) }
    when {
        agreement.active() -> Panel {
            PanelHeader(Icons.Monitor, "Ecrã externo ativo", remaining(agreement))
            PrimaryButton("Abrir como monitor", Icons.Monitor) { open(true) }
            EndButton("Encerrar o ecrã externo", busy, end)
        }
        agreement.pending -> PendingPanel(agreement, busy, end)
        else -> Panel {
            var minutes by rememberSaveable { mutableIntStateOf(60) }
            val text = if (agreement.state == ControlAgreement.DECLINED) "O último pedido foi recusado no computador."
            else "O dono do computador aceita no painel. Não dá controle do computador."
            PanelHeader(Icons.Monitor, "Pedir para ser ecrã externo", text)
            Durations(minutes) { minutes = it }
            PrimaryButton("Pedir", enabled = !busy) { center.requestDisplay(minutes) }
        }
    }
}

@Composable
private fun PendingPanel(agreement: ControlAgreement, busy: Boolean, cancel: () -> Unit) = Panel {
    val time = durations.firstOrNull { it.first == agreement.minutes }?.second?.lowercase() ?: "${agreement.minutes} min"
    PanelHeader(Icons.Computer, "À espera do computador", "Aceite o pedido no painel, em Ecrãs: $time.")
    SecondaryButton("Cancelar o pedido", enabled = !busy, onClick = cancel)
}

@Composable
private fun ControlRequest(center: ControlCenter, agreement: ControlAgreement, busy: Boolean) = Panel {
    var minutes by rememberSaveable { mutableIntStateOf(60) }
    var screen by rememberSaveable { mutableStateOf(true) }
    var saved by remember { mutableStateOf(center.savedPassword) }
    // Fora do estado guardado da atividade: só fica escrita, cifrada, se a pessoa o pedir.
    var password by remember { mutableStateOf("") }
    var keep by remember { mutableStateOf(false) }
    val text = when {
        agreement.active() -> "O acordo atual só deixa o computador controlar este celular. Um novo pedido substitui-o."
        agreement.state == ControlAgreement.DECLINED -> "O último pedido foi recusado no computador."
        else -> "O dono do computador aceita no painel. Pode encerrar quando quiser."
    }
    PanelHeader(Icons.Mouse, "Pedir para controlar", text)
    Durations(minutes) { minutes = it }
    FileSwitch("Ver o ecrã e ouvir o som", "Mostra o ecrã do computador neste celular.", screen) { screen = it }
    OutlinedTextField(
        password, { password = it }, Modifier.fillMaxWidth(), label = { Text("Senha de acesso (opcional)") }, singleLine = true,
        visualTransformation = PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
        supportingText = {
            Text(if (saved.isEmpty()) "Com uma senha do computador ligada a este celular, não é preciso aceitar lá." else "Vazio: usa a senha guardada.")
        },
    )
    if (password.isNotEmpty()) FileSwitch("Guardar a senha", "Fica cifrada neste celular, só para este computador.", keep) { keep = it }
    if (saved.isNotEmpty()) TextButton({ center.forgetPassword(); saved = "" }, Modifier.fillMaxWidth()) { Text("Esquecer a senha guardada") }
    PrimaryButton("Pedir", enabled = !busy) {
        center.request(minutes, screen, password.ifEmpty { saved }, keep)
        if (keep && password.isNotEmpty()) saved = password
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Durations(minutes: Int, choose: (Int) -> Unit) = FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
    durations.forEach { (value, label) -> FilterChip(minutes == value, { choose(value) }, { Text(label) }) }
}

@Composable
private fun Note(text: String) = Text(text, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)

@Composable
private fun EndButton(text: String, busy: Boolean, end: () -> Unit) =
    TextButton(end, Modifier.fillMaxWidth(), enabled = !busy) { Text(text, color = MaterialTheme.colorScheme.error) }

internal fun remaining(agreement: ControlAgreement): String {
    if (agreement.expiresAt == 0L) return "sem prazo"
    val minutes = (agreement.expiresAt - System.currentTimeMillis() / 1000 + 59) / 60
    return when {
        minutes < 60 -> "faltam $minutes min"
        minutes < 48 * 60 -> "faltam ${minutes / 60} h ${minutes % 60} min"
        else -> "faltam ${minutes / 1440} dias"
    }
}
