'use client';
import { Button } from '@/components/ui/button';
import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { Input } from '@/components/ui/input';
import { ResponseData } from '@/types/types';

export default function Home() {
  const router = useRouter();
  const [responseData, setResponseData] = useState(null);
  const [roomName, setRoomName] = useState('');
  const [rooms, setRooms] = useState<string[]>([]);

  const SERVER_GATEWAY_URL = process.env.NEXT_PUBLIC_SERVER_GATEWAY_URL;

  useEffect(() => {
    const fetchRooms = async () => {
      try {
        const response = await fetch(`${SERVER_GATEWAY_URL}/getRooms`, {
          method: 'GET',
          headers: {
            'Content-Type': 'application/json',
          },
        });

        const data = await response.json();
        console.log('Chat page response:', data as ResponseData);
        setRooms(data.body || []);

        return data;
      } catch (error) {
        console.error('Error fetching chat page:', error);
        return null;
      }
    };

    fetchRooms();
  }, []);

  const handleHealthCall = async () => {
    try {
      const response = await fetch(`${SERVER_GATEWAY_URL}/health`);

      const data = await response.json();
      console.log('Health response:', data);
      setResponseData(data);
    } catch (error) {
      console.error('Error fetching health:', error);
    }
  };

  const handleCreateChatRoom = async (roomName: string) => {
    console.log('Creating chat room with name:', roomName);
    try {
      const response = await fetch(`${SERVER_GATEWAY_URL}/createRoom`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          roomName: roomName,
        }),
      });

      const data = await response.json();

      console.log('Create chat page response:', data);
      setResponseData(data);
      setRooms((prevRooms) => [...prevRooms, roomName]);
    } catch (error) {
      console.error('Error creating chat page:', error);
    }
  };

  const handleChatPageDirection = async (chatId: string) => {
    // try {
    //   const response = await fetch(`${SERVER_GATEWAY_URL}/chat/${chatId}`);
    //   const data = await response.json();
    //   console.log('Chat page response:', data);
    //   setResponseData(data);
    // } catch (error) {
    //   console.error('Error fetching chat page:', error);
    // }
    router.push(`/chat/${chatId}`); // Navigate to the chat page with the specified ID
  };

  return (
    <div className="flex flex-col flex-1 p-16 gap-8 items-center justify-center bg-zinc-50 font-sans dark:bg-black">
      Home
      <section className="flex flex-col gap-4 items-center justify-center">
        <Button onClick={() => handleHealthCall()}>
          Server Health Checkpoint
        </Button>
        <div className="mt-4">
          {responseData && (
            <pre className="bg-gray-100 p-4 rounded">
              {JSON.stringify(responseData, null, 2)}
            </pre>
          )}
          <Button onClick={() => setResponseData(null)}>🗑️</Button>
        </div>
      </section>
      <section className="flex flex-col gap-4 items-center justify-center">
        <form
          className="flex flex-col gap-4 items-center justify-center"
          onSubmit={(e) => {
            e.preventDefault();
            handleCreateChatRoom(roomName);
          }}
        >
          <Input
            placeholder="Enter Room Name"
            type="text"
            onChange={(e) => setRoomName(e.target.value)}
          />
          <Button type="submit">Create Room</Button>
        </form>
      </section>
      <section className="flex flex-col gap-4 items-center justify-center">
        <h2>Available Rooms:</h2>
        <ul>
          {rooms.map((room) => (
            <li key={room}>
              <Button onClick={() => handleChatPageDirection(room)}>
                Go to Chat Page (ID: {room})
              </Button>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
