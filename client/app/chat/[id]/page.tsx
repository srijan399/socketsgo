'use client';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { use, useEffect, useRef, useState } from 'react';

type Props = {
  params: Promise<{
    id: string;
  }>;
};

type ChatMessage = {
  message: string;
};

export default function ChatPage({ params }: Props) {
  const { id } = use(params);

  const SERVER_GATEWAY_URL = process.env.NEXT_PUBLIC_SERVER_GATEWAY_URL;

  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const fetchChatHistory = async () => {
      try {
        const response = await fetch(`${SERVER_GATEWAY_URL}/chat/${id}`);

        if (!response.ok) {
          throw new Error('Failed to fetch chat history');
        }

        const data = await response.json();

        setMessages(data.body || []);
      } catch (err) {
        console.error(err);
      }
    };

    fetchChatHistory();

    socketRef.current = new WebSocket(`ws://localhost:3030/ws/${id}`);

    socketRef.current.onopen = () => {
      console.log(`Connected to room ${id}`);
    };

    socketRef.current.onmessage = (event) => {
      const message: ChatMessage = JSON.parse(event.data);

      setMessages((prev) => [...prev, message]);
    };

    socketRef.current.onerror = (err) => {
      console.error('WebSocket error:', err);
    };

    socketRef.current.onclose = () => {
      console.log('WebSocket disconnected');
    };

    return () => {
      socketRef.current?.close();
    };
  }, [SERVER_GATEWAY_URL, id]);

  const handleSendMessage = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    if (!socketRef.current) return;

    const formData = new FormData(e.currentTarget);

    const message = formData.get('message') as string;

    if (!message.trim()) return;

    socketRef.current.send(
      JSON.stringify({
        message,
      }),
    );

    e.currentTarget.reset();
  };

  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-6 py-8">
      <section className="text-center">
        <h1 className="text-4xl font-bold">Chat Room</h1>

        <p className="text-zinc-500">Room: {id}</p>
      </section>

      <section className="flex h-100 w-150 flex-col gap-2 overflow-y-auto rounded border p-4">
        {messages.length === 0 ? (
          <p className="text-center text-zinc-500">No messages yet.</p>
        ) : (
          messages.map((msg, index) => (
            <div key={index} className="rounded border p-2">
              {msg.message}
            </div>
          ))
        )}
      </section>

      <form onSubmit={handleSendMessage} className="flex w-150 gap-2">
        <Input type="text" name="message" placeholder="Type your message..." />

        <Button type="submit">Send</Button>
      </form>
    </div>
  );
}
