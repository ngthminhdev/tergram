#!/usr/bin/env python3
"""
Export Telegram session string
Requires: pip install telethon
"""

from telethon import TelegramClient
from telethon.sessions import StringSession
import asyncio

API_ID = 32900283
API_HASH = "c67b383b22fd9b1078fa1ba0f36032cb"
PHONE = "+84343892050"

async def main():
    # Create client with StringSession
    async with TelegramClient(StringSession(), API_ID, API_HASH) as client:
        await client.start(phone=PHONE)
        
        # Get session string
        session_string = client.session.save()
        
        print("\n" + "="*60)
        print("SESSION STRING (save this):")
        print("="*60)
        print(session_string)
        print("="*60)
        print("\nSave this string to use in your app!")
        print("Keep it SECRET - it's like your password!")

if __name__ == '__main__':
    asyncio.run(main())
