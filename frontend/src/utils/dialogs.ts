import { Dialogs } from '@wailsio/runtime';

type OpenOptions = Dialogs.OpenFileDialogOptions;

export function openFile(options: OpenOptions & { AllowsMultipleSelection: true }): Promise<string[]>;
export function openFile(options: OpenOptions & { AllowsMultipleSelection?: false }): Promise<string>;
export function openFile(options: OpenOptions): Promise<string | string[]>;
export async function openFile(options: OpenOptions): Promise<string | string[]> {
    try {
        return await Dialogs.OpenFile(options);
    } catch (error) {
        // Windows may report cancellation as an error instead of an empty selection.
        const reason = error instanceof Error ? error.message : String(error);
        if (/(?:^|: )cancelled by user$/i.test(reason)) {
            return options.AllowsMultipleSelection ? [] : '';
        }
        throw error;
    }
}
