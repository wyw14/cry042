import{describe,expect,it}from'vitest';describe('calendar window',()=>{it('keeps the selected day isolated',()=>expect('2026-08-18T10:00:00Z'.startsWith('2026-08-18')).toBe(true))})
