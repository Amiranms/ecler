import styles from "./AddPrivateChatData.module.css";
import AddChatForm from "./AddChatForm";
import ChatsList from "./ChatsList";

export default function AddPrivateChatData() {
  return (
    <div className={styles.container}>
      <AddChatForm />
      <ChatsList />
    </div>
  );
}
