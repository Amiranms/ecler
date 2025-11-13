import { useState } from "react";
import styles from "./ChatContainer.module.css";

// 0. реализовать всё в качестве одного компонента,
// 1. вынести в разные компоненты

export default function ChatContainer() {
  const [isSideBarOpened, setIsSideBarOpened] = useState(false);

  return (
    <div className={styles.chatContainer}>
      <div className={styles.mainArea}>
        <div className={styles.messageArea}>
          Lorem ipsum, dolor sit amet consectetur adipisicing elit. Aspernatur
          laudantium, repudiandae architecto iure blanditiis dignissimos debitis
          cumque optio aliquid labore esse fugiat qui, obcaecati iste autem
          harum vero distinctio nulla? Lorem ipsum dolor sit amet consectetur
          adipisicing elit. Soluta deleniti minima at impedit commodi, adipisci
          ab quos maiores! Nobis vel deleniti illo quisquam quidem ullam quam
          aliquam impedit magni asperiores? Lorem ipsum dolor sit amet
          consectetur adipisicing elit. Perferendis sapiente modi nisi illo, eum
          labore doloribus quo rem? Totam, numquam obcaecati illo sequi
          blanditiis ducimus sapiente enim aspernatur veritatis dicta. Lorem
          ipsum dolor, sit amet consectetur adipisicing elit. Voluptas suscipit
          eveniet fugiat sint quia dignissimos et itaque quis at corporis, esse
          animi hic vel dolorem nulla quisquam laborum earum natus.
        </div>
        <div className={styles.inputArea}>
          <input
            className={styles.inputForm}
            type="text"
            placeholder="Введите сообщение..."
          />
          <div className={styles.chatButtons}>
            <div className={styles.chatModeButtons}>
              <button className={styles.chatModeButton}>
                <img src="/deepthing-atom.png" />
                DeepThink
              </button>
              <button className={styles.chatModeButton}>
                <img src="/web-button.png" />
                Search
              </button>
              <button className={styles.chatModeButton}>
                <img src="/quiz-button.png" />
                Quiz
              </button>
              <button className={styles.chatModeButton}>
                <img src="/roadmap-button.png" />
                RoadMap
              </button>
            </div>
            <div className={styles.chatControlButtons}>
              <button className={styles.chatControlButton}>
                <img src="/attach-file.png" />{" "}
              </button>
              <button
                className={`${styles.chatControlButton} ${styles.chatControlButtonOutlined}`}
              >
                <img src="/up-arrow.png" />
              </button>
            </div>
          </div>
        </div>
      </div>
      <div className={styles.sideBar}>
        <h1> Menu </h1>
        <ul>
          <li>team</li>
          <li>my chats</li>
        </ul>
      </div>
    </div>
  );
}
