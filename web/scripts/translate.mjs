import fs from 'fs/promises';
import path from 'path';
import axios from 'axios';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

// Configuration
const SOURCE_LANG = process.env.SOURCE_LANG || 'zh-CN';
const TARGET_LANG = process.argv[2] || 'ko';
const BATCH_SIZE = 20;

const AI_API_KEY = process.env.AI_API_KEY;
const AI_BASE_URL = process.env.AI_BASE_URL || 'https://ai-gateway.g2h3.com/v1';
const AI_MODEL = process.env.AI_MODEL || 'glm-4.7';

if (!AI_API_KEY) {
    console.error('Error: AI_API_KEY environment variable is not set.');
    process.exit(1);
}

const LOCALES_DIR = path.resolve(__dirname, '../src/i18n/locales');
const SOURCE_FILE = path.join(LOCALES_DIR, `${SOURCE_LANG}.json`);
const TARGET_FILE = path.join(LOCALES_DIR, `${TARGET_LANG}.json`);

async function translate() {
    try {
        console.log(`Loading source: ${SOURCE_LANG}, target: ${TARGET_LANG}`);
        console.log(`Using AI Model: ${AI_MODEL}`);
        console.log(`Using Base URL: ${AI_BASE_URL}`);

        const sourceData = JSON.parse(await fs.readFile(SOURCE_FILE, 'utf-8'));
        let targetData = {};

        try {
            targetData = JSON.parse(await fs.readFile(TARGET_FILE, 'utf-8'));
        } catch (e) {
            console.log(`Target file ${TARGET_LANG}.json not found or empty, creating new...`);
            targetData = { translation: {} };
        }

        const sourceTranslations = sourceData.translation || {};
        const targetTranslations = targetData.translation || {};

        // Find keys to translate
        const keysToTranslate = Object.keys(sourceTranslations).filter(key => {
            return !targetTranslations[key] || targetTranslations[key] === '';
        });

        if (keysToTranslate.length === 0) {
            console.log('No new strings to translate.');
            return;
        }

        console.log(`Found ${keysToTranslate.length} strings to translate.`);

        for (let i = 0; i < keysToTranslate.length; i += BATCH_SIZE) {
            const batch = keysToTranslate.slice(i, i + BATCH_SIZE);
            const batchToTranslate = {};
            batch.forEach(key => {
                batchToTranslate[key] = sourceTranslations[key];
            });

            console.log(`Translating batch ${Math.floor(i / BATCH_SIZE) + 1}/${Math.ceil(keysToTranslate.length / BATCH_SIZE)}...`);

            const translatedBatch = await callAI(batchToTranslate);

            // Merge results
            Object.assign(targetTranslations, translatedBatch);

            // Write progressively to avoid data loss
            targetData.translation = targetTranslations;
            await fs.writeFile(TARGET_FILE, JSON.stringify(targetData, null, 2), 'utf-8');
        }

        console.log('Translation completed successfully!');
    } catch (error) {
        if (error.response) {
            console.error('API Error:', JSON.stringify(error.response.data, null, 2));
        } else {
            console.error('Translation failed:', error);
        }
    }
}

async function callAI(batch) {
    const prompt = `Translate the following JSON translation values from ${SOURCE_LANG} to the language with code "${TARGET_LANG}".
- Keep the keys exactly as they are.
- Preserve placeholders like {{count}}, {{name}}, {{symbol}}, etc.
- Return ONLY the valid JSON object.
- The values are for a user interface. Keep translations concise and natural.

${JSON.stringify(batch, null, 2)}`;

    const response = await axios.post(`${AI_BASE_URL}/messages`, {
        model: AI_MODEL,
        system: 'You are a professional software translator. You only output valid JSON. Do not include any explanation or markdown code blocks, just the JSON object.',
        messages: [
            { role: 'user', content: prompt }
        ],
        max_tokens: 4096,
        temperature: 0
    }, {
        headers: {
            'x-api-key': AI_API_KEY,
            'anthropic-version': '2023-06-01',
            'Content-Type': 'application/json'
        }
    });

    const content = response.data.content[0].text;
    try {
        return JSON.parse(content);
    } catch (e) {
        console.error('Failed to parse AI response:', content);
        throw e;
    }
}

translate();
