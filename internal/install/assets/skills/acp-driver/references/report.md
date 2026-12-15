# Report format

`acp report --evidence "..."` should state, in order: the ticket, the result, the evidence (commands run and their outcome), changed paths, and remaining work. The owner reviews and accepts with `acp close`. After a restart read your receipt with `acp status $ACP_TICKET` before doing anything again.
