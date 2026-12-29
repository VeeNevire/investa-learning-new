<?php

namespace App\Support;

use RuntimeException;
use Symfony\Component\HttpFoundation\BinaryFileResponse;
use ZipArchive;

/**
 * Writes one plain sheet as a real Excel file. Text is stored as text, so
 * leading zeros stay and a value such as "=1+1" never runs as a formula.
 */
class Xlsx
{
    private const PARTS = [
        '[Content_Types].xml' => '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>',
        '_rels/.rels' => '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>',
        'xl/_rels/workbook.xml.rels' => '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>',
        'xl/workbook.xml' => '<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Data" sheetId="1" r:id="rId1"/></sheets></workbook>',
    ];

    /**
     * @param  list<string>  $headers
     * @param  array<array-key, list<string|int>>  $rows
     */
    public static function download(string $name, array $headers, array $rows): BinaryFileResponse
    {
        $sheet = '<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetFormatPr defaultColWidth="22" defaultRowHeight="15"/><sheetData>'
            .implode('', array_map(self::row(...), [$headers, ...$rows]))
            .'</sheetData></worksheet>';

        $path = (string) tempnam(sys_get_temp_dir(), 'xlsx');
        $zip = new ZipArchive;

        if ($zip->open($path, ZipArchive::OVERWRITE) !== true) {
            throw new RuntimeException("Cannot write {$path}");
        }

        foreach ([...self::PARTS, 'xl/worksheets/sheet1.xml' => $sheet] as $part => $xml) {
            $zip->addFromString($part, '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'.$xml);
        }

        $zip->close();

        return response()->download($path, $name, [
            'Content-Type' => 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        ])->deleteFileAfterSend();
    }

    /**
     * @param  list<string|int>  $cells
     */
    private static function row(array $cells): string
    {
        return '<row>'.implode('', array_map(fn (string|int $cell) => is_int($cell)
            ? "<c><v>{$cell}</v></c>"
            : '<c t="inlineStr"><is><t xml:space="preserve">'.self::text($cell).'</t></is></c>', $cells)).'</row>';
    }

    /**
     * XML does not allow control characters, not even escaped.
     */
    private static function text(string $value): string
    {
        return htmlspecialchars((string) preg_replace('/[\x00-\x08\x0B\x0C\x0E-\x1F]/', '', $value), ENT_XML1 | ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
    }
}
