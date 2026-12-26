export function onlyTheSwitch(event: MouseEvent) {
	const target = event.target as Element;

	if (target instanceof HTMLInputElement || target.closest("[data-part='control']")) return;

	event.preventDefault();
}
