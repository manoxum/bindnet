package com.bindnet.node.ui

import android.content.Intent
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.remember
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import com.bindnet.node.control.ControlActivity
import com.bindnet.node.control.ControlCenter
import com.bindnet.node.control.ControlState
import com.bindnet.node.core.Pairing
import com.bindnet.node.core.control.ControlAgreement
import kotlinx.coroutines.delay

private val durations = listOf(15 to "15 min", 60 to "1 h", 480 to "8 h", 1440 to "1 dia", 0 to "Sem prazo")

/** Acordo para controlar o computador: pedir, esperar, abrir e encerrar. */
@Composable
fun AgreementScreen(center: ControlCenter, pairing: Pairing, back: () -> Unit) {
    val state by center.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    BackHandler(onBack = back)
    FollowAgreement(center, state.agreement?.pending == true)
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconButton(back) { Icon(Icons.Back, "Voltar") }
            ScreenTitle("Controlar", "O rato e o teclado de ${pairing.peerName}, neste celular.")
        }
        val agreement = state.agreement
        when {
            agreement == null -> Panel {
                PanelHeader(Icons.Mouse, "Acordo de controle", state.error.ifEmpty { "A perguntar ao computador…" }, tint(state.error.isNotEmpty()))
            }
            agreement.controls() -> ActivePanel(agreement, state.busy, center::end) {
                context.startActivity(Intent(context, ControlActivity::class.java))
            }
            agreement.pending -> Panel {
                PanelHeader(Icons.Mouse, "À espera do computador", "Aceite o pedido no painel, em Ecrãs: ${terms(agreement)}.")
                SecondaryButton("Cancelar o pedido", enabled = !state.busy, onClick = center::end)
            }
            else -> {
                // O computador controla este celular: pode também usá-lo como monitor.
                if (agreement.active()) Panel {
                    PanelHeader(Icons.Monitor, "Monitor extra", "O celular passa a ser uma extensão do ecrã do computador.")
                    PrimaryButton("Abrir como monitor", Icons.Monitor) { context.startActivity(Intent(context, ControlActivity::class.java)) }
                }
                RequestPanel(agreement, state.busy, center::request)
            }
        }
        if (agreement != null && state.error.isNotEmpty()) {
            Text(state.error, Modifier.padding(horizontal = 4.dp), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.error)
        }
    }
}

@Composable
private fun ActivePanel(agreement: ControlAgreement, busy: Boolean, end: () -> Unit, open: () -> Unit) = Panel {
    PanelHeader(Icons.Mouse, "Controle ativo", "${if (agreement.screen) "Rato, teclado, ecrã e som" else "Rato e teclado"} · ${remaining(agreement)}")
    PrimaryButton("Controlar", Icons.Mouse, onClick = open)
    Text(
        "O computador precisa do programa Bindnet aberto, com a sessão iniciada, e de estar na mesma rede ou ligado por cabo.",
        style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
    TextButton(end, Modifier.fillMaxWidth(), enabled = !busy) { Text("Encerrar o controle", color = MaterialTheme.colorScheme.error) }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun RequestPanel(agreement: ControlAgreement, busy: Boolean, request: (Int, Boolean, String) -> Unit) = Panel {
    var minutes by rememberSaveable { mutableIntStateOf(60) }
    var screen by rememberSaveable { mutableStateOf(true) }
    // Fora do estado guardado: a senha não fica escrita em lado nenhum.
    var password by remember { mutableStateOf("") }
    val text = when {
        agreement.active() -> "O acordo atual só deixa o computador controlar este celular. Um novo pedido substitui-o."
        agreement.state == ControlAgreement.DECLINED -> "O último pedido foi recusado no computador."
        else -> "O dono do computador aceita no painel. Pode encerrar quando quiser."
    }
    PanelHeader(Icons.Mouse, "Pedir para controlar", text)
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        durations.forEach { (value, label) -> FilterChip(minutes == value, { minutes = value }, { Text(label) }) }
    }
    FileSwitch("Ver o ecrã e ouvir o som", "Mostra o ecrã do computador neste celular.", screen) { screen = it }
    OutlinedTextField(
        password, { password = it }, Modifier.fillMaxWidth(), label = { Text("Senha de acesso (opcional)") }, singleLine = true,
        visualTransformation = PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
        supportingText = { Text("Com a senha que o computador definiu para este celular, não é preciso aceitar lá.") },
    )
    PrimaryButton("Pedir", enabled = !busy) { request(minutes, screen, password) }
}

/** Atalho no Início e no ecrã do computador. */
@Composable
fun ControlShortcut(center: ControlCenter, open: () -> Unit) {
    val state by center.state.collectAsStateWithLifecycle()
    FollowAgreement(center, state.agreement?.pending == true)
    Panel(onClick = open) {
        PanelHeader(Icons.Mouse, "Controlar", summary(state)) { Icon(Icons.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
    }
}

private fun summary(state: ControlState): String {
    val agreement = state.agreement
    return when {
        agreement?.controls() == true -> "Ativo · ${remaining(agreement)}"
        agreement?.pending == true -> "À espera de aceitação no computador."
        else -> "Usar o rato e o teclado do computador daqui."
    }
}

/** O celular não recebe ligações: pergunta, mais vezes enquanto espera a resposta. */
@Composable
private fun FollowAgreement(center: ControlCenter, waiting: Boolean) {
    val owner = LocalLifecycleOwner.current
    LaunchedEffect(center, waiting) {
        owner.repeatOnLifecycle(Lifecycle.State.STARTED) {
            while (true) {
                center.refresh()
                delay(if (waiting) 3_000 else 15_000)
            }
        }
    }
}

@Composable
private fun tint(problem: Boolean) = if (problem) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary

private fun terms(agreement: ControlAgreement): String {
    val time = durations.firstOrNull { it.first == agreement.minutes }?.second?.lowercase() ?: "${agreement.minutes} min"
    return if (agreement.screen) "$time, com ecrã e som" else time
}

private fun remaining(agreement: ControlAgreement): String {
    if (agreement.expiresAt == 0L) return "sem prazo"
    val minutes = (agreement.expiresAt - System.currentTimeMillis() / 1000 + 59) / 60
    return when {
        minutes < 60 -> "faltam $minutes min"
        minutes < 48 * 60 -> "faltam ${minutes / 60} h ${minutes % 60} min"
        else -> "faltam ${minutes / 1440} dias"
    }
}
