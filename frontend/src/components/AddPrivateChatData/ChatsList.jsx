import styles from "./AddPrivateChatData.module.css";
import ChatListEntry from "./ChatListEntry.jsx";

export default function ChatsList() {
  return (
    <div className={styles.chats}>
      <ChatListEntry delButtonText={"Del"}> #1 </ChatListEntry>
      <ChatListEntry delButtonText={"Del"}> #2 </ChatListEntry>
      <ChatListEntry delButtonText={"Del"}> #3 </ChatListEntry>
    </div>
  );
}
