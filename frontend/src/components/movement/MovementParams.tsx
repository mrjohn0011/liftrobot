import { useMovementParams } from '../../context/MovementParamsContext';
import Slider from '../common/Slider';

const MovementParams: React.FC = () => {
  const {
    speed, setSpeed,
    timeout, setTimeout,
    minDistance, setMinDistance,
    minDistanceEnabled, setMinDistanceEnabled,
  } = useMovementParams();

  return (
    <div className="flex flex-col gap-4">
      <Slider
        prefix="Скорость"
        min={0}
        max={100}
        value={speed}
        onChange={setSpeed}
        postfixFormat={v => `${v}%`}
      />

      <Slider
        prefix="Таймаут"
        min={100}
        max={2000}
        step={100}
        value={timeout}
        onChange={setTimeout}
        postfixFormat={v => `${v / 1000} c`}
      />

      <Slider
        prefix="Мин. дист."
        min={20}
        max={500}
        step={10}
        value={minDistance}
        disabled={!minDistanceEnabled}
        onChange={setMinDistance}
        postfixFormat={v => `${v} мм`}
        onSwitch={setMinDistanceEnabled}
      />
    </div >
  );
}

MovementParams.displayName = 'MovementParams';
export default MovementParams;
